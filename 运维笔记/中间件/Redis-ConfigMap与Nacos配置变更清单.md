# Redis ConfigMap 与 Nacos 配置变更清单

> 来源：用户提供的 3 张配置对比截图。  
> 范围：仅整理截图中标注为“修改”“新增”“可选新增”的项目，未标注变更的字段不列入修改清单。  
> 状态：仅完成文档整理，尚未修改集群中的 ConfigMap、Nacos 配置或 Secret。

## 统一处理要求

- `新 Redis 地址` 需要替换为实际 Redis 服务地址。截图未提供具体地址。
- 本清单将密码字段统一按 Kubernetes Secret 注入整理，不在 ConfigMap 中写入明文密码。图片 1 明确要求 Secret 注入，图片 2、3 只标注“新增密码字段”，因此图片 2、3 的注入方式需要在执行前确认。Secret 名称和 key 按现有部署约定补齐。
- 新增端口的目标值均为 `6379`。`account-center-configmap` 和 `bohrium-core-configmap` 中的端口属于“可选新增”。
- 字段名区分大小写，按下表原样保留。`finance-web-configmap` 使用 `REDIS_PWD`，不要改成 `REDIS_PASSWORD`。
- `literature-sage` 和 `literature-parser-service` 的现有 `redis.db` 保持不变。

## 一、第一张图

| ConfigMap | 需要修改或新增的项目 | 处理方式 |
|---|---|---|
| `account-center-configmap` | `REDIS_HOST`：`redis` → 新 Redis 地址<br>`REDIS_PWD`：空 → Secret 注入密码<br>`REDIS_PORT`：可选新增 | `REDIS_PORT` 如新增，设置为 `6379` |
| `bohrium-core-configmap` | `REDIS_HOST`：`redis` → 新 Redis 地址<br>`REDIS_PASSWORD`：未配置 → Secret 注入密码<br>`REDIS_PORT`：可选新增 | `REDIS_PORT` 如新增，设置为 `6379` |
| `launching-apiserver-configmap` | `REDIS_HOST_BHOR`：`redis` → 新 Redis 地址<br>`REDIS_PW_BHOR`：未配置 → Secret 注入密码<br>`REDIS_HOST_LAUNCHING`：`redis` → 新 Redis 地址<br>`REDIS_PW_LAUNCHING`：已引用 Secret 但值为空 → 补齐 Secret 注入密码 | 保留现有 `REDIS_PORT_*` 和 `REDIS_DB_*` |
| `launching-controller-configmap` | `REDIS_HOST_BHOR`：`redis` → 新 Redis 地址<br>`REDIS_PW_BHOR`：未配置 → Secret 注入密码<br>`REDIS_HOST_LAUNCHING`：`redis` → 新 Redis 地址<br>`REDIS_PW_LAUNCHING`：空 → Secret 注入密码 | 保留现有 `REDIS_PORT_*` 和 `REDIS_DB_*` |
| `platform-gateway-configmap` | `redis_host`：`redis` → 新 Redis 地址<br>`redis_password`：空 → Secret 注入密码 | 保留现有 `redis_port` 和 `redis_db` |

## 二、第二张图

| ConfigMap / Nacos Data ID | 需要修改或新增的项目 | 处理方式 |
|---|---|---|
| `gkx-api-configmap` | 修改 `REDIS_HOST`<br>新增 `REDIS_PASSWORD`<br>新增 `REDIS_PORT` | `REDIS_PORT=6379`，密码通过 Secret 注入 |
| `paper-server-configmap` | 修改 `REDIS_HOST`<br>新增 `REDIS_PASSWORD`<br>新增 `REDIS_PORT` | `REDIS_PORT=6379`，密码通过 Secret 注入 |
| `literature-sage` | 修改 `redis.addr`<br>新增 `redis.password` | 保留现有 `redis.db`，密码通过 Secret 注入 |
| `literature-parser-service` | 修改 `redis.addr`<br>新增 `redis.password` | 保留现有 `redis.db`，密码通过 Secret 注入 |

## 三、第三张图

| ConfigMap | 需要修改或新增的项目 | 处理方式 |
|---|---|---|
| `agent-platform-configmap` | `REDIS_HOST`：`172.23.0.90` → 新 Redis 地址<br>新增 `REDIS_PASSWORD` | 密码通过 Secret 注入 |
| `finance-web-configmap` | `REDIS_HOST`：`172.23.0.90` → 新 Redis 地址<br>新增 `REDIS_PWD`<br>新增 `REDIS_PORT` | 使用 `REDIS_PWD`，不要使用 `REDIS_PASSWORD`；`REDIS_PORT=6379`；密码通过 Secret 注入 |
| `good-server-configmap` | `REDIS_HOST`：`172.23.0.90` → 新 Redis 地址<br>新增 `REDIS_PASSWORD`<br>新增 `REDIS_PORT` | `REDIS_PORT=6379`，密码通过 Secret 注入 |
| `trade-platform-configmap`（`tp-server`） | `REDIS_HOST`：`172.23.0.90` → 新 Redis 地址<br>新增 `REDIS_PASSWORD` | 密码通过 Secret 注入 |
| `sigma-search-api-configmap` | 修改 `REDIS_HOST`、`CACHE_REDIS_HOST`、`AGENT_REDIS_HOST`<br>新增 `REDIS_PASSWORD`、`CACHE_REDIS_PASSWORD`、`AGENT_REDIS_PASSWORD`<br>新增 `CACHE_REDIS_PORT` | 三组 Host 都指向新 Redis 地址；三组密码都通过 Secret 注入；`CACHE_REDIS_PORT=6379` |
| `sigma-search-scheduler-configmap` | 修改 `REDIS_HOST`、`CACHE_REDIS_HOST`、`AGENT_REDIS_HOST`<br>新增 `REDIS_PASSWORD`、`CACHE_REDIS_PASSWORD`、`AGENT_REDIS_PASSWORD`<br>新增 `CACHE_REDIS_PORT`<br>新增 `REDIS_PORT` | 三组 Host 都指向新 Redis 地址；三组密码都通过 Secret 注入；`CACHE_REDIS_PORT=6379`、`REDIS_PORT=6379` |
| `gkx-issr-api-configmap` | `REDIS_HOST`：`172.23.0.90` → 新 Redis 地址<br>新增 `REDIS_PASSWORD`<br>新增 `REDIS_PORT` | `REDIS_PORT=6379`，密码通过 Secret 注入 |

## 执行前核对清单

- [ ] 确认实际新 Redis 地址，并替换所有 `新 Redis 地址` 占位描述。
- [ ] 确认 Secret 名称、key 以及各工作负载的引用方式。
- [ ] 检查密码字段名是否与表格完全一致，尤其是 `REDIS_PWD`、`REDIS_PASSWORD`、`REDIS_PW_*` 三类命名。
- [ ] 确认 `account-center-configmap`、`bohrium-core-configmap` 的 `REDIS_PORT` 是否需要显式新增。
- [ ] 修改后验证各服务实际读取的环境变量与 Redis DB 是否符合预期。
