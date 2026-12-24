# Redis 配置变更执行清单

> 只列需要修改、新增或可选新增的字段。每一行对应一个字段，便于逐项核对。  
> 当前仅完成整理，未修改 ConfigMap、Nacos 配置或 Secret。

## 目标值说明

| 类型 | 目标值 | 说明 |
|---|---|---|
| Redis 地址 | `新 Redis 地址` | 截图没有给出具体地址，执行前替换为实际地址 |
| Redis 密码 | Secret 注入 | 图片 1 明确要求 Secret 注入。图片 2、3 只写“新增密码字段”，是否沿用 Secret 方式需要执行前确认 |
| Redis 端口 | `6379` | 下表中标记为“可选新增”的端口不属于必改项 |

## 必须修改或新增

### 第一张图

| ConfigMap | 配置项 | 当前值 | 修改后 | 动作 | 备注 |
|---|---|---|---|---|---|
| `account-center-configmap` | `REDIS_HOST` | `redis` | 新 Redis 地址 | 修改 |  |
| `account-center-configmap` | `REDIS_PWD` | 空 | Secret 注入密码 | 修改 |  |
| `bohrium-core-configmap` | `REDIS_HOST` | `redis` | 新 Redis 地址 | 修改 |  |
| `bohrium-core-configmap` | `REDIS_PASSWORD` | 未配置 | Secret 注入密码 | 新增 |  |
| `launching-apiserver-configmap` | `REDIS_HOST_BHOR` | `redis` | 新 Redis 地址 | 修改 |  |
| `launching-apiserver-configmap` | `REDIS_PW_BHOR` | 未配置 | Secret 注入密码 | 新增 |  |
| `launching-apiserver-configmap` | `REDIS_HOST_LAUNCHING` | `redis` | 新 Redis 地址 | 修改 |  |
| `launching-apiserver-configmap` | `REDIS_PW_LAUNCHING` | 已引用 Secret，值为空 | Secret 注入密码 | 修改 | 补齐 Secret 实际值 |
| `launching-controller-configmap` | `REDIS_HOST_BHOR` | `redis` | 新 Redis 地址 | 修改 |  |
| `launching-controller-configmap` | `REDIS_PW_BHOR` | 未配置 | Secret 注入密码 | 新增 |  |
| `launching-controller-configmap` | `REDIS_HOST_LAUNCHING` | `redis` | 新 Redis 地址 | 修改 |  |
| `launching-controller-configmap` | `REDIS_PW_LAUNCHING` | 空 | Secret 注入密码 | 修改 |  |
| `platform-gateway-configmap` | `redis_host` | `redis` | 新 Redis 地址 | 修改 |  |
| `platform-gateway-configmap` | `redis_password` | 空 | Secret 注入密码 | 修改 |  |

### 第二张图

| ConfigMap / Nacos Data ID | 配置项 | 当前值 | 修改后 | 动作 | 备注 |
|---|---|---|---|---|---|
| `gkx-api-configmap` | `REDIS_HOST` | 已配置，具体值未展开 | 新 Redis 地址 | 修改 |  |
| `gkx-api-configmap` | `REDIS_PASSWORD` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |
| `gkx-api-configmap` | `REDIS_PORT` | 未配置 | `6379` | 新增 |  |
| `paper-server-configmap` | `REDIS_HOST` | 已配置，具体值未展开 | 新 Redis 地址 | 修改 |  |
| `paper-server-configmap` | `REDIS_PASSWORD` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |
| `paper-server-configmap` | `REDIS_PORT` | 未配置 | `6379` | 新增 |  |
| `literature-sage` | `redis.addr` | 已配置，具体值未展开 | 新 Redis 地址 | 修改 | 保留现有 `redis.db` |
| `literature-sage` | `redis.password` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |
| `literature-parser-service` | `redis.addr` | 已配置，具体值未展开 | 新 Redis 地址 | 修改 | 保留现有 `redis.db` |
| `literature-parser-service` | `redis.password` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |

### 第三张图

| ConfigMap | 配置项 | 当前值 | 修改后 | 动作 | 备注 |
|---|---|---|---|---|---|
| `agent-platform-configmap` | `REDIS_HOST` | `172.23.0.90` | 新 Redis 地址 | 修改 |  |
| `agent-platform-configmap` | `REDIS_PASSWORD` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |
| `finance-web-configmap` | `REDIS_HOST` | `172.23.0.90` | 新 Redis 地址 | 修改 |  |
| `finance-web-configmap` | `REDIS_PWD` | 未配置 | Secret 注入密码 | 新增 | 字段名必须是 `REDIS_PWD` |
| `finance-web-configmap` | `REDIS_PORT` | 未配置 | `6379` | 新增 |  |
| `good-server-configmap` | `REDIS_HOST` | `172.23.0.90` | 新 Redis 地址 | 修改 |  |
| `good-server-configmap` | `REDIS_PASSWORD` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |
| `good-server-configmap` | `REDIS_PORT` | 未配置 | `6379` | 新增 |  |
| `trade-platform-configmap`（`tp-server`） | `REDIS_HOST` | `172.23.0.90` | 新 Redis 地址 | 修改 |  |
| `trade-platform-configmap`（`tp-server`） | `REDIS_PASSWORD` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |
| `sigma-search-api-configmap` | `REDIS_HOST` | 已配置，属于 `REDIS_*` 组 | 新 Redis 地址 | 修改 |  |
| `sigma-search-api-configmap` | `CACHE_REDIS_HOST` | 已配置，属于 `CACHE_REDIS_*` 组 | 新 Redis 地址 | 修改 |  |
| `sigma-search-api-configmap` | `AGENT_REDIS_HOST` | 已配置，属于 `AGENT_REDIS_*` 组 | 新 Redis 地址 | 修改 |  |
| `sigma-search-api-configmap` | `REDIS_PASSWORD` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |
| `sigma-search-api-configmap` | `CACHE_REDIS_PASSWORD` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |
| `sigma-search-api-configmap` | `AGENT_REDIS_PASSWORD` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |
| `sigma-search-api-configmap` | `CACHE_REDIS_PORT` | 未配置 | `6379` | 新增 |  |
| `sigma-search-scheduler-configmap` | `REDIS_HOST` | 已配置，属于 `REDIS_*` 组 | 新 Redis 地址 | 修改 |  |
| `sigma-search-scheduler-configmap` | `CACHE_REDIS_HOST` | 已配置，属于 `CACHE_REDIS_*` 组 | 新 Redis 地址 | 修改 |  |
| `sigma-search-scheduler-configmap` | `AGENT_REDIS_HOST` | 已配置，属于 `AGENT_REDIS_*` 组 | 新 Redis 地址 | 修改 |  |
| `sigma-search-scheduler-configmap` | `REDIS_PASSWORD` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |
| `sigma-search-scheduler-configmap` | `CACHE_REDIS_PASSWORD` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |
| `sigma-search-scheduler-configmap` | `AGENT_REDIS_PASSWORD` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |
| `sigma-search-scheduler-configmap` | `CACHE_REDIS_PORT` | 未配置 | `6379` | 新增 |  |
| `sigma-search-scheduler-configmap` | `REDIS_PORT` | 未配置 | `6379` | 新增 |  |
| `gkx-issr-api-configmap` | `REDIS_HOST` | `172.23.0.90` | 新 Redis 地址 | 修改 |  |
| `gkx-issr-api-configmap` | `REDIS_PASSWORD` | 未配置 | Secret 注入密码 | 新增 | 注入方式需按实际部署确认 |
| `gkx-issr-api-configmap` | `REDIS_PORT` | 未配置 | `6379` | 新增 |  |

## 可选新增

| ConfigMap | 配置项 | 当前值 | 新增值 | 备注 |
|---|---|---|---|---|
| `account-center-configmap` | `REDIS_PORT` | 未设置，使用默认 `6379` | `6379` | 是否显式新增按应用要求决定 |
| `bohrium-core-configmap` | `REDIS_PORT` | 未设置，使用默认 `6379` | `6379` | 是否显式新增按应用要求决定 |

## 执行前只需确认这几项

- [ ] 新 Redis 的实际地址。
- [ ] Secret 名称、key，以及各服务采用的注入方式。
- [ ] 图片 2、3 中新增密码字段是否全部通过 Secret 注入。
- [ ] `account-center-configmap` 和 `bohrium-core-configmap` 是否需要显式新增 `REDIS_PORT`。
- [ ] 修改后逐项核对字段名，尤其是 `REDIS_PWD`、`REDIS_PASSWORD` 和 `REDIS_PW_*`。
