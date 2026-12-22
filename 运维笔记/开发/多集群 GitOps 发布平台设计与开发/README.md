# 多集群 GitOps 发布平台 · 实例管理

[架构设计](../../设计/多集群%20GitOps%20发布平台设计与开发/架构设计.md) · [开发约定](../../设计/多集群%20GitOps%20发布平台设计与开发/开发文档.md)

单机开发版，Go 1.24.5+、Gin、MySQL 8+、Vue 3、TypeScript、Element Plus。只监听本机回环地址。无用户认证和生产 RBAC，不要通过代理对外开放。操作审计记录服务进程用户，不代表已认证的实际操作人。

## 本机启动

1. 创建专用的空数据库（例如 gitops_instances），为服务账号授权该库的建表、外键引用、查询、新增和更新权限。首次启动自动执行 schema.sql 和 audit.sql，已有表不会被清空。后续结构变更需单独迁移。
2. 在仓库外配置 MYSQL_DSN，格式为 Go MySQL 驱动的 DSN，如 USER:PASSWORD@tcp(127.0.0.1:3306)/gitops_instances。请通过本地密钥管理器注入，勿将真实凭据写入笔记或命令历史。
3. 使用 Node.js 22.12+ 和 npm，在本目录执行 `sh run.sh`。脚本在临时目录安装依赖、编译并提供同源页面，MySQL 持久化位置由 DSN 决定。按 Ctrl+C 停止服务。
4. 打开 [实例管理](http://127.0.0.1:18763)，填写名称、唯一标识、分组、HTTPS 地址。实例可先保存后绑定凭据。标识不可编辑，归档后仍保留。停用会停止后续自动检查。

## 可选的只读连接检查

在服务启动前将 ARGO_BINDINGS 设为仓库外 JSON 文件的绝对路径。示例仅含引用，Token 文件仅放原始只读 Token，不加 Bearer 前缀。限制两个文件的读取权限。

~~~json
[{"URL":"https://argo.example.com","Read":"argo-read","TokenFile":"/path/outside/vault/readonly-token","CA":"","CAFile":""}]
~~~

页面填写完全一致的 API 地址（不带末尾斜杠）与只读凭据引用 argo-read。私有 CA 需在 JSON 中填写 CA 引用名和 CAFile 绝对路径，页面填写相同引用。每次检查重新读取文件，轮换凭据无需重启。禁止跨地址重定向，强制 TLS 校验。先检查 session/userinfo，再检查 applications 列表，仅执行 GET。检查成功只代表可登录并读取列表，不保证全部项目可见。调度器每 15 秒轮询到期实例，有只读引用且启用时才自动检查，默认周期 60 秒。页面可手动刷新。

## 接口和验证

前缀为 `/api/v1/argocd/instances`，GET 列表或 /{id}，POST 创建或 /test 保存前测试，PUT /{id} 更新，POST /{id}/enable、/disable、/test，DELETE /{id} 逻辑删除。写请求要求 X-Console: gitops 与 JSON 数据，更新、启停和删除须携带 config_version。界面在客户端筛选分页，适用于小规模实例。配置以 JSON 保存，名称和地址为生成列，变更与审计在同一事务提交。

- 在仓库外的构建副本执行 `go test -v ./...`，默认运行本地 TLS 模拟测试。提供 TEST_DSN 指向名称以 _test 结尾的隔离库后启用 MySQL 集成测试。
- 仅在空白验收库启动服务后，在构建副本 web 下执行 `node smoke.mjs`（需要 Chrome）。测试会创建并归档临时实例。
- 当前只包含 API 直连与只读验证。发布凭据引用和并发数为预留字段。尚未实现 Agent、集群及应用持久化采集、审批、发布或 Sync。后续引入部署绑定和任务表时必须增加删除保护。
