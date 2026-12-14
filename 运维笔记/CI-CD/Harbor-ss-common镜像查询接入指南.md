# Harbor ss-common 镜像查询接入指南

本文给需要从 Harbor 查询镜像列表的开发人员。查询结果是 `192.168.152.88:32001/ss-common/仓库名:标签`，可直接作为完整镜像引用。

## 接入前准备

- Harbor 地址为 `http://192.168.152.88:32001`，项目为 `ss-common`。调用端需要能访问这个内网地址。当前入口使用 HTTP，通过内部 HTTPS 入口接入时也要相应替换示例中的地址。
- 向运维申请 `ss-common` 项目的只读机器人凭据，由安全渠道交付。凭据应放在密钥管理系统或仅应用可读的文件中，权限建议为 `0600`。
- 本例使用 `robot$ss-common+image-reader`，只授予列仓库、列镜像、读镜像元数据和列标签权限。拉取镜像需要另有授权。

示例读取如下结构的 `harbor-reader.json`。实际密钥由运维提供，不写入代码、日志和 Git。

```json
{"name":"robot$ss-common+image-reader","secret":"<由运维提供>"}
```

## 用 curl 验证账号并查询指定仓库

在能访问 Harbor 的机器上安装 `curl` 和 `jq`，将凭据文件放在当前目录，命名为 `harbor-reader.json`。下面以 `ss-common/crawler-agent` 为例，每行输出一个标签。

```bash
jq -er '"user = " + ((.name + ":" + .secret) | @json)' ./harbor-reader.json | \
  curl -fsS --config - \
    'http://192.168.152.88:32001/api/v2.0/projects/ss-common/repositories/crawler-agent/artifacts?with_tag=true&page=1&page_size=100' | \
  jq -r '.[].tags[]?.name'
```

凭据通过标准输入传给 `curl`，不会出现在命令参数或输出里。成功返回列表表示账号具备该仓库的读取权限。遇到 `401` 或 `403` 时查看 `curl` 的报错。请求成功但没有输出时，当前页没有带标签的镜像。

查询其他仓库时，把 URL 中 `/repositories/` 后的 `crawler-agent` 替换成相对仓库名。多级仓库用双重编码，例如 `crawler-agent/crawler-agent` 写作 `crawler-agent%252Fcrawler-agent`。`page_size` 限制的是每页镜像条目数，超过一页时递增 `page`，或使用下文的批量命令。

## 查询所有仓库与标签

在能访问 Harbor 的机器上，将凭据文件保存为当前目录下的 `harbor-reader.json`，或通过 `HARBOR_CREDENTIAL_FILE` 指定文件路径。使用 Python 3.7+，只依赖标准库。

```bash
python3 -c '
import base64
import json
import os
from urllib.parse import quote
from urllib.request import Request, urlopen

registry = "192.168.152.88:32001"
base = f"http://{registry}/api/v2.0/projects/ss-common"
with open(os.environ.get("HARBOR_CREDENTIAL_FILE", "./harbor-reader.json")) as f:
    cred = json.load(f)
auth = base64.b64encode((cred["name"] + ":" + cred["secret"]).encode()).decode()

def list_all(path, extra=""):
    page = 1
    while True:
        url = f"{base}/{path}?page={page}&page_size=100{extra}"
        req = Request(url, headers={"Authorization": "Basic " + auth})
        with urlopen(req, timeout=15) as response:
            rows = json.load(response) or []
        yield from rows
        if len(rows) < 100:
            return
        page += 1

for repo in list_all("repositories"):
    name = repo["name"]
    relative_name = name.split("/", 1)[1]
    encoded = quote(quote(relative_name, safe=""), safe="")
    for artifact in list_all(f"repositories/{encoded}/artifacts", "&with_tag=true"):
        for tag in artifact.get("tags") or []:
            tag_name = tag["name"]
            print(f"{registry}/{name}:{tag_name}")
'
```

示例输出：

```text
192.168.152.88:32001/ss-common/crawler-agent:431017-arm64
```

脚本会分别对仓库列表和镜像列表翻页，支持多级仓库名，仅输出带标签的镜像。同一镜像如果有多个标签，会输出多行。需要识别无标签镜像时，请读取 `/artifacts` 返回的 `digest`。

2026-12-03 在 `serops` 使用只读机器人验证通过，当次共返回 674 个带标签的镜像引用，涉及 278 个有标签的仓库。数量会随仓库内容变化。

## 应用接入时调用的 API

| 用途 | 方法与路径 | 提取字段 |
| --- | --- | --- |
| 获取项目仓库 | `GET /api/v2.0/projects/ss-common/repositories?page=1&page_size=100` | `name` |
| 获取仓库镜像与标签 | `GET /api/v2.0/projects/ss-common/repositories/{repository_name}/artifacts?page=1&page_size=100&with_tag=true` | `tags[].name`、`digest`、`push_time` |

认证使用 HTTP Basic Auth，用户名是完整机器人账号名，密码是机器人密钥。`repository_name` 使用去掉 `ss-common/` 的相对仓库名。多级仓库名进行两次 URL 编码，例如 `crawler-agent/crawler-agent` 写成 `crawler-agent%252Fcrawler-agent`。

## 常见错误

| 错误 | 检查项 |
| --- | --- |
| `401` | 机器人用户名是否完整、密钥是否正确、账号是否已过期 |
| `403` | 机器人是否具备 `ss-common` 的仓库及镜像查询权限 |
| `404` | 仓库是否存在、是否去掉了 `ss-common/`、多级仓库名是否双重编码 |
| `SyntaxError: f-string expression part cannot include a backslash` | 使用本文写法，先取 `tag_name = tag["name"]` 再拼接 |

Harbor 返回的是仓库里的库存。查询 Kubernetes 节点缓存或工作负载正在使用的镜像，需要访问 Kubernetes 对应接口。
