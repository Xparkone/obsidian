package main

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

//go:embed schema.sql
var schema string

//go:embed audit.sql
var audit string

type Store struct{ *sql.DB }

func openDB(dsn string) Store {
	cfg, e := mysql.ParseDSN(dsn)
	if e != nil || cfg.DBName == "" {
		log.Fatal("请配置 MYSQL_DSN，指定独立数据库")
	}
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 10 * time.Second
	cfg.WriteTimeout = 10 * time.Second
	db, e := sql.Open("mysql", cfg.FormatDSN())
	if e != nil {
		log.Fatal("数据库配置无效")
	}
	db.SetMaxOpenConns(10)
	for _, q := range []string{schema, audit, inventorySQL, clustersSQL, appsSQL} {
		if _, e = db.Exec(q); e != nil {
			log.Fatal("数据库连接或建表失败", e)
		}
	}
	return Store{db}
}

const fields = `SELECT id,config,enabled,config_version,health_status,COALESCE(DATE_FORMAT(last_check_at,'%Y-%m-%dT%H:%i:%sZ'),''),last_error,
 COALESCE(cluster_count,0),COALESCE(application_count,0),COALESCE(DATE_FORMAT(last_success,'%Y-%m-%dT%H:%i:%s.%fZ'),''),
 COALESCE(DATE_FORMAT(last_attempt,'%Y-%m-%dT%H:%i:%s.%fZ'),''),COALESCE(error_message,'')
 FROM argocd_instance LEFT JOIN argocd_inventory ON argocd_id=id WHERE deleted_at IS NULL `

func scan(row interface{ Scan(...any) error }) (v Instance, e error) {
	var b []byte
	if e = row.Scan(&v.ID, &b, &v.Enabled, &v.Version, &v.Health, &v.Last, &v.Error, &v.Clusters, &v.Apps, &v.Success, &v.Attempt, &v.CollectionError); e == nil {
		e = json.Unmarshal(b, &v.Config)
	}
	return
}
func fail(c *gin.Context, n int, msg string) { c.AbortWithStatusJSON(n, gin.H{"error": msg}) }
func dbErr(c *gin.Context, e error) {
	var m *mysql.MySQLError
	if errors.As(e, &m) && m.Number == 1062 {
		fail(c, 409, "实例标识已使用（含已归档实例）")
		return
	}
	if errors.Is(e, sql.ErrNoRows) {
		fail(c, 404, "实例不存在")
		return
	}
	fail(c, 500, "数据库操作失败")
}
func (s Store) list(c *gin.Context) {
	rows, e := s.Query(fields + "ORDER BY id DESC")
	if e != nil {
		dbErr(c, e)
		return
	}
	defer rows.Close()
	list := []Instance{}
	for rows.Next() {
		v, e := scan(rows)
		if e != nil {
			dbErr(c, e)
			return
		}
		list = append(list, v)
	}
	if rows.Err() != nil {
		dbErr(c, rows.Err())
		return
	}
	c.JSON(200, list)
}
func (s Store) check(ctx context.Context, v Instance) (string, error) {
	msg := probe(ctx, v.Config)
	status := "healthy"
	if msg != "" {
		status = "failed"
	}
	r, e := s.Exec("UPDATE argocd_instance SET health_status=?,last_error=?,last_check_at=UTC_TIMESTAMP(6) WHERE id=? AND config_version=? AND enabled=1 AND deleted_at IS NULL", status, msg, v.ID, v.Version)
	if e == nil {
		if n, _ := r.RowsAffected(); n == 0 {
			return "", sql.ErrNoRows
		}
	}
	return msg, e
}
func (s Store) monitor() {
	for range time.Tick(15 * time.Second) {
		s.collectDue()
	}
}
func (s Store) collectDue() {
	rows, e := s.Query(fields + "AND enabled=1 AND JSON_UNQUOTE(config->'$.readonly_credential_id')<>'' AND (last_attempt IS NULL OR last_check_at IS NULL OR TIMESTAMPDIFF(SECOND,last_attempt,UTC_TIMESTAMP())>=CAST(config->>'$.check_interval' AS UNSIGNED)) ORDER BY last_attempt LIMIT 20")
	if e != nil {
		log.Print("无法获取待检查实例")
		return
	}
	var due []Instance
	for rows.Next() {
		if v, e := scan(rows); e == nil {
			due = append(due, v)
		}
	}
	rows.Close()
	var wg sync.WaitGroup
	limit := make(chan struct{}, 4)
	for _, v := range due {
		limit <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-limit }()
			if _, e := s.collect(context.Background(), v); e != nil {
				log.Print("检查结果未写入 ", v.ID)
			}
		}()
	}
	wg.Wait()
}
func (s Store) handle(c *gin.Context) {
	var v Instance
	var e error
	action := c.Param("action")
	raw := c.Param("id")
	if raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			fail(c, 400, "实例 ID 无效")
			return
		}
		v, e = scan(s.QueryRow(fields+"AND id=?", id))
		if e != nil {
			dbErr(c, e)
			return
		}
		if c.Request.Method == "GET" {
			c.JSON(200, v)
			return
		}
		if action == "refresh" || action == "test" {
			if !v.Enabled {
				fail(c, 409, "实例已停用")
				return
			}
			fn := s.check
			if action == "refresh" {
				fn = s.collect
			}
			msg, e := fn(c.Request.Context(), v)
			if e != nil {
				dbErr(c, e)
				return
			}
			c.JSON(200, gin.H{"error": msg})
			return
		}
	}
	prev := v.Config
	var input Instance
	if c.ShouldBindJSON(&input) != nil {
		fail(c, 400, "请提供 JSON 参数")
		return
	}
	if raw != "" && input.Version != v.Version {
		fail(c, 409, "配置已变化，请刷新")
		return
	}
	if raw == "" || c.Request.Method == "PUT" {
		if !input.valid() || raw != "" && input.Code != v.Code {
			fail(c, 400, "请检查名称、标识、HTTPS 地址、引用和数值范围")
			return
		}
		if c.FullPath() == base+"/test" {
			c.JSON(200, gin.H{"error": probe(c.Request.Context(), input.Config)})
			return
		}
		v.Config = input.Config
		v.Enabled = input.Enabled
		action = "update"
	} else if c.Request.Method == "DELETE" {
		action = "delete"
	} else if action == "enable" || action == "disable" {
		v.Enabled = action == "enable"
	} else {
		fail(c, 404, "操作不存在")
		return
	}
	data, _ := json.Marshal(v.Config)
	tx, e := s.Begin()
	if e != nil {
		dbErr(c, e)
		return
	}
	defer tx.Rollback()
	if raw == "" {
		action = "create"
		r, err := tx.Exec("INSERT INTO argocd_instance(code,config,enabled) VALUES(?,?,?)", v.Code, string(data), v.Enabled)
		if err != nil {
			dbErr(c, err)
			return
		}
		v.ID, _ = r.LastInsertId()
	} else {
		r, err := tx.Exec("UPDATE argocd_instance SET config=?,enabled=?,config_version=config_version+1,health_status='unknown',last_check_at=NULL,last_error='',deleted_at=IF(?,UTC_TIMESTAMP(6),NULL) WHERE id=? AND config_version=? AND deleted_at IS NULL", string(data), v.Enabled, action == "delete", v.ID, v.Version)
		if err != nil {
			dbErr(c, err)
			return
		}
		if n, _ := r.RowsAffected(); n != 1 {
			fail(c, 409, "配置已变化，请刷新")
			return
		}
	}
	if raw != "" && (prev.Server != v.Server || prev.Read != v.Read || prev.CA != v.CA || action == "delete") {
		for _, table := range []string{"argocd_application", "argocd_cluster", "argocd_inventory"} {
			if _, e = tx.Exec("DELETE FROM "+table+" WHERE argocd_id=?", v.ID); e != nil {
				dbErr(c, e)
				return
			}
		}
	}
	_, e = tx.Exec("INSERT INTO audit_log(instance_id,action,actor,config_version) VALUES(?,?,?,?)", v.ID, action, os.Getenv("USER"), v.Version+1)
	if e != nil {
		dbErr(c, e)
		return
	}
	if e = tx.Commit(); e != nil {
		dbErr(c, e)
		return
	}
	c.JSON(200, gin.H{"id": v.ID, "config_version": v.Version + 1})
}

const base = "/api/v1/argocd/instances"

func (s Store) router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	gin.EnableJsonDecoderDisallowUnknownFields()
	r := gin.New()
	r.Use(gin.Recovery(), func(c *gin.Context) {
		if c.Request.Host != "127.0.0.1:18763" || c.Request.Method != "GET" && (c.GetHeader("X-Console") != "gitops" || c.GetHeader("Origin") != "" && c.GetHeader("Origin") != "http://127.0.0.1:18763") {
			fail(c, 403, "仅允许本机控制台操作")
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32768)
	})
	r.GET(base, s.list)
	r.POST(base, s.handle)
	r.POST(base+"/test", s.handle)
	r.GET(base+"/:id", s.handle)
	r.GET(base+"/:id/:kind", s.resources)
	r.PUT(base+"/:id", s.handle)
	r.DELETE(base+"/:id", s.handle)
	r.POST(base+"/:id/:action", s.handle)
	r.Static("/assets", "web/dist/assets")
	r.StaticFile("/", "web/dist/index.html")
	return r
}
func main() {
	s := openDB(os.Getenv("MYSQL_DSN"))
	defer s.Close()
	go s.monitor()
	log.Fatal(s.router().Run("127.0.0.1:18763"))
}
