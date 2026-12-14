# GKX 节点镜像查询接入指南

开发或监控程序可以通过 `region-gkx` 的 Kubernetes API 查询各节点上报的镜像名称、Tag、digest 和大小。调用方只需能访问网关，无需登录节点或启动本地代理。

> **接入状态**：2026-12-03 已从 `serops` 验证专用身份能通过网关查询 61 个节点、2,624 条镜像记录。当前集群的共享授权仍会给该身份附加代理资源的写权限。已有凭据仅用于运维验证，正式接入前请向运维确认权限验收结果并获取专用凭据。

## 开始前需要哪些文件

| 文件 | 用途 |
| --- | --- |
| `node-image-reader.kubeconfig` | `kubectl` 的连接配置，指定网关地址及下面两个文件 |
| `region-gkx-ca.crt` | 验证 HTTPS 网关证书，`curl` 和 `kubectl` 均可使用 |
| `node-image-reader.token` | 接口认证使用的短期 Bearer Token |

向运维获取已验收的配置，把三个文件放在同一目录。如果应用直接调用 HTTPS API，只需要 CA 和 Token。确保 Token 文件只对调用进程可读，定期轮换，避免写入代码、Git 或日志。以下命令在配置文件所在目录执行，需要 `jq` 和 `kubectl` 或 `curl`。

## 接口与返回字段

网关地址为 `https://192.168.152.72/kubernetes/region-gkx`。在这个地址后拼接下表路径。

| 查询 | 方法与路径 | 需要的权限 | 返回字段 |
| --- | --- | --- | --- |
| 所有节点 | `GET /api/v1/nodes` | `nodes/list` | `items[].metadata.name`、`items[].status.images[]` |
| 指定节点 | `GET /api/v1/nodes/{node}` | `nodes/get` | `metadata.name`、`status.images[]` |

每条镜像记录可包含多个 `names[]`，通常包括带 Tag 或 digest 的镜像引用。`sizeBytes` 是镜像记录中的大小字段。匹配镜像时请遍历全部 `names[]`，并比较完整镜像引用。

## 快速验证

### 用 kubectl 查询所有节点

```bash
kubectl --kubeconfig ./node-image-reader.kubeconfig get --raw /api/v1/nodes |
  jq -r '.items[] | .metadata.name as $node |
    .status.images[]? | .names[]? | [$node, .] | @tsv'
```

每行输出一个节点名和一个镜像引用。同一镜像可能同时输出 Tag 和 digest 两行。需要统计镜像条数时，按 `status.images` 的元素计数。

### 用 curl 查询指定节点

下面以 `192.168.202.66` 为例。Token 通过标准输入交给 `curl`，不会出现在命令参数或正常输出中。

```bash
jq -Rser 'sub("[\r\n]+$"; "") | select(length > 0) |
    "header = " + (("Authorization: Bearer " + .) | @json)' ./node-image-reader.token |
  curl -fsS --config - --cacert ./region-gkx-ca.crt \
    'https://192.168.152.72/kubernetes/region-gkx/api/v1/nodes/192.168.202.66' |
  jq -r '.status.images[]? | .names[]?'
```

把 URL 中最后一段替换为目标节点名。接口返回的是 kubelet 上报的节点镜像清单，可能受数量上限影响。查不到指定镜像时，请运维通过节点上的 `crictl images` 复核。镜像存在也无法单独证明它由预热 Agent 拉取。

## 常见错误

| 症状 | 检查项 |
| --- | --- |
| `curl: (60)` 或 `x509` | 检查 CA 文件是否可读、是否匹配当前网关证书 |
| HTTP `401` | 检查凭据文件是否正确、Token 是否过期 |
| HTTP `403` | 确认账号身份是否正确，并具有所需的节点读取权限 |
| 请求成功但输出为空 | 检查对应节点的 `status.images`，确认过滤时使用了完整镜像名 |
