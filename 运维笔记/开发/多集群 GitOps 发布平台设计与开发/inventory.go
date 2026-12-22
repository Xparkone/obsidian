package main

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

//go:embed inventory.sql
var inventorySQL string

//go:embed clusters.sql
var clustersSQL string

//go:embed apps.sql
var appsSQL string

type Cluster struct {
	Name, Server, ServerVersion string
	ConnectionState             struct{ Status string }
	Info                        struct {
		ServerVersion   string
		ConnectionState struct{ Status string }
	}
}
type Application struct {
	Metadata struct{ Name, Namespace string }
	Spec     struct {
		Project     string
		Destination struct{ Name, Server, Namespace string }
		SyncPolicy  struct{ Automated *struct{ Enabled *bool } }
	}
	Status struct {
		Sync struct {
			Status, Revision string
			Revisions        []string
		}
		Health struct{ Status string }
	}
}
type Snapshot struct {
	Clusters []Cluster
	Apps     []Application
}

func (s *Snapshot) decode(path string, raw json.RawMessage) bool {
	if strings.HasPrefix(path, "/api/v1/clusters") {
		if json.Unmarshal(raw, &s.Clusters) != nil {
			return false
		}
		seen := map[string]bool{}
		for i := range s.Clusters {
			c := &s.Clusters[i]
			u, e := url.Parse(c.Server)
			if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || seen[c.Server] {
				return false
			}
			seen[c.Server] = true
			if c.Info.ConnectionState.Status != "" {
				c.ConnectionState.Status = c.Info.ConnectionState.Status
			}
			if c.Info.ServerVersion != "" {
				c.ServerVersion = c.Info.ServerVersion
			}
		}
		return true
	}
	if json.Unmarshal(raw, &s.Apps) != nil {
		return false
	}
	seen := map[[2]string]bool{}
	for _, a := range s.Apps {
		k := [2]string{a.Metadata.Namespace, a.Metadata.Name}
		if a.Metadata.Name == "" || seen[k] {
			return false
		}
		seen[k] = true
	}
	return true
}

// One writer per instance in this single-process service. No network IO inside the transaction.
var running sync.Map

func (s Store) collect(ctx context.Context, v Instance) (string, error) {
	if _, busy := running.LoadOrStore(v.ID, true); busy {
		return "正在采集，请稍后刷新", nil
	}
	defer running.Delete(v.ID)
	var snap Snapshot
	msg := fetch(ctx, v.Config, &snap)
	err := s.persist(v, snap, msg)
	if err != nil && err != sql.ErrNoRows && msg == "" {
		msg = "资源写入失败，保留上次数据"
		err = s.persist(v, Snapshot{}, msg)
	}
	return msg, err
}
func (s Store) persist(v Instance, snap Snapshot, msg string) error {
	tx, e := s.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var id int64
	if e = tx.QueryRow("SELECT id FROM argocd_instance WHERE id=? AND enabled=1 AND deleted_at IS NULL AND config_version=? FOR UPDATE", v.ID, v.Version).Scan(&id); e != nil {
		return e
	}
	status := "healthy"
	if msg != "" {
		status = "failed"
	}
	if _, e = tx.Exec("UPDATE argocd_instance SET health_status=?,last_check_at=UTC_TIMESTAMP(6),last_error=? WHERE id=?", status, msg, id); e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT INTO argocd_inventory(argocd_id,last_attempt,error_message) VALUES(?,UTC_TIMESTAMP(6),?) ON DUPLICATE KEY UPDATE last_attempt=UTC_TIMESTAMP(6),error_message=?", id, msg, msg); e != nil {
		return e
	}
	if msg != "" {
		return tx.Commit()
	}
	// A single DB timestamp marks all rows of the new snapshot.
	var stamp string
	if e = tx.QueryRow("SELECT CAST(last_attempt AS CHAR) FROM argocd_inventory WHERE argocd_id=?", id).Scan(&stamp); e != nil {
		return e
	}
	for _, c := range snap.Clusters {
		_, e = tx.Exec(`INSERT INTO argocd_cluster(argocd_id,server,cluster_name,connection_status,kubernetes_version,collected_at)
 VALUES(?,?,?,?,?,?) ON DUPLICATE KEY UPDATE cluster_name=?,connection_status=?,kubernetes_version=?,collected_at=?`, id, c.Server, c.Name, c.ConnectionState.Status, c.ServerVersion, stamp, c.Name, c.ConnectionState.Status, c.ServerVersion, stamp)
		if e != nil {
			return e
		}
	}
	for _, a := range snap.Apps {
		d := a.Spec.Destination
		auto := a.Spec.SyncPolicy.Automated
		enabled := auto != nil && (auto.Enabled == nil || *auto.Enabled)
		rev := a.Status.Sync.Revision
		if len(a.Status.Sync.Revisions) > 0 {
			rev = strings.Join(a.Status.Sync.Revisions, ", ")
		}
		data := []any{a.Spec.Project, d.Name, d.Server, d.Namespace, a.Status.Sync.Status, a.Status.Health.Status, rev, enabled, stamp}
		args := append([]any{id, a.Metadata.Namespace, a.Metadata.Name}, data...)
		_, e = tx.Exec(`INSERT INTO argocd_application(argocd_id,app_namespace,app_name,project,destination_name,destination_server,namespace,sync_status,health_status,current_revision,auto_sync,collected_at)
 VALUES(?,?,?,?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE project=?,destination_name=?,destination_server=?,namespace=?,sync_status=?,health_status=?,current_revision=?,auto_sync=?,collected_at=?`, append(args, data...)...)
		if e != nil {
			return e
		}
	}
	for _, table := range []string{"argocd_application", "argocd_cluster"} {
		if _, e = tx.Exec("DELETE FROM "+table+" WHERE argocd_id=? AND collected_at<>?", id, stamp); e != nil {
			return e
		}
	}
	if _, e = tx.Exec("UPDATE argocd_inventory SET last_success=last_attempt,cluster_count=?,application_count=? WHERE argocd_id=?", len(snap.Clusters), len(snap.Apps), id); e != nil {
		return e
	}
	return tx.Commit()
}

func (s Store) resources(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, 400, "实例 ID 无效")
		return
	}
	v, e := scan(s.QueryRow(fields+"AND id=?", id))
	if e != nil {
		dbErr(c, e)
		return
	}
	q := `SELECT id AS cluster_id,cluster_name,server,connection_status,kubernetes_version FROM argocd_cluster WHERE argocd_id=? ORDER BY cluster_name,server`
	if c.Param("kind") == "applications" {
		q = `SELECT app_namespace,app_name,project,destination_name,destination_server,namespace,sync_status,health_status,current_revision,auto_sync,
 COALESCE((SELECT IF(COUNT(*)=1,MIN(c.id),NULL) FROM argocd_cluster c
 WHERE c.argocd_id=a.argocd_id AND
 ((a.destination_server<>'' AND c.server=a.destination_server) OR
 (a.destination_server='' AND a.destination_name<>'' AND c.cluster_name=a.destination_name))),0) AS cluster_id
 FROM argocd_application a WHERE a.argocd_id=? ORDER BY app_name,app_namespace`
	} else if c.Param("kind") != "clusters" {
		fail(c, 404, "资源不存在")
		return
	}
	rows, e := s.Query(q, v.ID)
	if e != nil {
		dbErr(c, e)
		return
	}
	defer rows.Close()
	cols, e := rows.Columns()
	if e != nil {
		dbErr(c, e)
		return
	}
	items := []gin.H{}
	for rows.Next() {
		values := make([]string, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if e = rows.Scan(ptrs...); e != nil {
			dbErr(c, e)
			return
		}
		item := gin.H{}
		for i, k := range cols {
			if k == "auto_sync" {
				item[k] = values[i] == "1"
			} else {
				item[k] = values[i]
			}
		}
		items = append(items, item)
	}
	if rows.Err() != nil {
		dbErr(c, rows.Err())
		return
	}
	c.JSON(200, items)
}
