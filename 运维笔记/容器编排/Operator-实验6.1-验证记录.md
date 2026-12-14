# Operator 实验 6.1 验证记录 —— kind + kubebuilder 全流程跑通

> 执行时间：2026-12-03 10:16–10:31（约 15 分钟）
> 目标：关闭 [[薄弱环节清单]] 第 6 条「controller-runtime 最小 Operator 跑通 reconcile」
> 收口标志：`Starting workers {"worker count": 1}` 出现在日志里 —— ✅ **已达成**
> 代码：`~/code/memcached`

---

## 一、环境（原本是 0，本轮全部补齐）

| 组件 | 之前 | 现在 | 备注 |
|---|---|---|---|
| Docker daemon | 未启动 | 28.3.3 运行中 | `open -a Docker`，已分配 8GB 内存 |
| kind | 未安装（只有残留的 kindest/node 镜像） | **0.30.0** | 装到 `~/.hermes/bin/kind`（`/usr/local/bin` 无写权限） |
| kubebuilder | 未安装 | **4.7.1**（K8s 1.33 vendor） | 装到 `~/.hermes/bin/kubebuilder` |
| kubectl | 已有 | `/usr/local/bin/kubectl` | — |
| Go | 已有 | 1.24.5 darwin/arm64 | — |
| 集群 | 无 | kind `op-exp`，**1 节点 Ready** | v1.34.0，containerd 2.1.3，起好耗时 17s |

> ⚠️ 教训：`brew install kind kubebuilder` 跑了 5 分钟超时无输出。改用直接下载二进制 → 3 秒完成。
> 本机 Go 在 `/usr/local/go/bin/go`（非 brew 装），`PATH` 需手动加。

---

## 二、脚手架（kubebuilder v4 的实际命令形态）

```bash
export PATH="$HOME/.hermes/bin:/usr/local/go/bin:$PATH"
mkdir -p ~/code/memcached && cd ~/code/memcached

kubebuilder init --domain example.com --repo example.com/memcached --skip-go-version-check
kubebuilder create api --group cache --version v1alpha1 --kind Memcached --resource --controller
```

**两个踩坑点：**

1. `kubebuilder create api` **不接受** `--skip-go-version-check`（只有 `init` 有）。传了会报 `unknown flag` 直接退出。
2. `--resource --controller` 必须显式传，否则交互式提问，在自动脚本里会卡住。

产物：`api/v1alpha1/memcached_types.go`、`internal/controller/memcached_controller.go`、`config/crd/bases/`、`bin/controller-gen`。

---

## 三、CRD 设计（v4 的 marker 写法）

`spec` 只留两个字段，够验证即可：

```go
type MemcachedSpec struct {
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=10
	// +kubebuilder:default=1
	Size int32 `json:"size"`

	// +kubebuilder:default="memcached:1.6-alpine"
	// +optional
	Image string `json:"image,omitempty"`
}
```

**注意 v4 与老版本的差异**：`metav1.ObjectMeta` 的 json tag 变成了 `json:"metadata,omitempty,omitzero"`（多了 `omitzero`），这是 Go 1.24 新 tag 的用法，老教程里没有。

`status` 用标准 `metav1.Condition`，加 `+listType=map` / `+listMapKey=type`，不然 Server-Side Apply 会报冲突：

```go
// +optional
// +listType=map
// +listMapKey=type
Conditions []metav1.Condition `json:"conditions,omitempty"`
```

`printcolumn` 让 `kubectl get memcached` 直接显示 SIZE / READY / AGE，比 `-o yaml` 好用得多。

---

## 四、Reconcile 的五个关键设计

```go
func (r *MemcachedReconciler) Reconcile(ctx, req) (ctrl.Result, error) {
	// ① NotFound 不是错误，直接返回——资源没了就该结束
	if apierrors.IsNotFound(err) { return ctrl.Result{}, nil }

	// ② finalizer 处理：先加后删，两个分支都必须有
	if !memcached.DeletionTimestamp.IsZero() { ... }
	if !controllerutil.ContainsFinalizer(memcached, memcachedFinalizer) {
		controllerutil.AddFinalizer(...)
		return ctrl.Result{Requeue: true}, nil   // ③ 改完立即 Requeue，别往下走
	}

	// ④ CreateOrUpdate：幂等核心，op 会告诉你 created/updated/unchanged
	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, deploy, func() error {
		...
		return controllerutil.SetControllerReference(memcached, deploy, r.Scheme)  // ⑤ 归属
	})

	// ⑥ 状态回写单独走 Status().Update()
	meta.SetStatusCondition(&memcached.Status.Conditions, cond)
	r.Status().Update(ctx, memcached)
}
```

**为什么这几点不能省：**

| 点 | 省了会怎样 |
|---|---|
| ① NotFound 判断 | 资源删除后每轮都报 error，event 刷屏 |
| ② finalizer 两个分支 | 删 CR 时卡在 Terminating 不动 |
| ③ 加完 finalizer 立即 Requeue | 后续 `Status().Update()` 会因 resourceVersion 冲突报 409 |
| ④ CreateOrUpdate | 自己写 Get→判断→Create/Update，容易漏字段导致无限 reconcile |
| ⑤ SetControllerReference | Controller 重启后孤儿 Deployment 不会被回收 |
| ⑥ Status 子资源单独更新 | 主资源 update 会覆盖其他 controller 写的字段 |

`Owns(&appsv1.Deployment{})` 是关键一行——它让 Deployment 变化（比如 Pod 挂了 → ReplicaSet 变 → Deployment status 变）自动触发 CR 的 reconcile，不需要轮询。

---

## 五、实测结果（每一条都是真实回显）

### 5.1 收口标志

```
INFO	Starting workers	{"controller": "memcached", "worker count": 1}
```

—— 与 [[K8s-Operator开发实战]] §2.4 的结论完全对上（`MaxConcurrentReconciles` 默认 1）。

### 5.2 CR → Deployment → Pod

```bash
$ kubectl apply -k config/samples/
memcached.cache.example.com/memcached-sample created

$ kubectl get memcacheds
NAME               SIZE   READY   AGE
memcached-sample   2      2       55s

$ kubectl get deploy
NAME                         READY   UP-TO-DATE   AVAILABLE
memcached-sample-memcached   2/2     2            2
```

`READY 2` 这一列是 `printcolumn` 读 `.status.readyReplicas` 出来的，说明状态回写生效。

### 5.3 扩缩容

```bash
$ kubectl patch memcached memcached-sample --type=merge -p '{"spec":{"size":4}}'
$ kubectl get memcached
NAME               SIZE   READY   AGE
memcached-sample   4      4       83s
```

### 5.4 Pod 自愈

删掉一个 Pod（`2vs7s`），25 秒后 Pod 数仍是 4，且新 Pod 名 `8jdst` 顶替：

```
memcached-sample-memcached-795b7c5b4d-8g54g   10:29:16
memcached-sample-memcached-795b7c5b4d-8jdst   10:29:45   ← 新建
memcached-sample-memcached-795b7c5b4d-92cqg   10:29:16
memcached-sample-memcached-795b7c5b4d-vjtq6   10:28:18
```

> 注意：这一步**不是 Operator 的功劳**，是 Deployment/ReplicaSet 自己做的。Operator 的价值在于「Deployment 的期望副本数」和「CR 的 spec.size」保持一致——这才是 reconcile 的语义层。

### 5.5 真的能读写

```bash
$ kubectl exec <pod> -- sh /tmp/mc_test.sh
STORED
VALUE foo 0 3
bar
END
```

### 5.6 CR 删除 → 级联回收

```bash
$ kubectl delete memcached memcached-sample
$ kubectl get deploy,pods
No resources found in default namespace.
```

日志里对应一行 `cleaning up before deletion` —— finalizer 分支执行到了。

---

## 六、遇到的问题与解决

| 现象 | 原因 | 解决 |
|---|---|---|
| `unknown flag: --skip-go-version-check` | 该 flag 只属于 `init` 子命令 | 从 `create api` 去掉 |
| `undefined: SchemeBuilder`（write_file 单文件 lint） | 该符号在 `groupversion_info.go`，单文件校验看不到 package 上下文 | 假警报，`go build ./...` 才是真相 |
| `zz_generated.deepcopy.go: in.Foo undefined` | 改了 types 但没重新生成 | `make manifests generate` |
| `"k8s.io/apimachinery/pkg/types" imported and not used` | 脚手架模板带了但没用到 | 删掉 import |
| `Warning: unrecognized format "int32"` | kubectl 对 OpenAPI format 的宽松警告 | 无害，CRD 正常 Established=True |
| 日志短时间刷了 20 次 `deployment reconciled` | Pod 重建期间 `Owns` 触发多次事件 | 属正常事件风暴，稳定后自动停（15s 内 0 新增） |
| `go build` 首次极慢 | 下载 30+ 个依赖包 | 耐心等，后续有缓存 |

---

## 七、这条缺口关闭后的判断

**[[薄弱环节清单]] #6 从 🟡 变 ✅。**

`kubebuilder init && make run` 全流程已经用真实回显验过，不再只是「笔记里写过」。

**顺带刷新的数据（12/03）：**

- 笔记总数 **164 篇**（此前记 163）
- 十项验收标准：❌ 3 · 🟡 6 · ✅ 1（首条 ✅ 诞生）

**下一步最省力的两条（都不用新环境）：**

1. **#8 自定义指标 HPA** —— 集群还在跑，装个 metrics-server 就能补一半
2. **#5 PSA/OPA/Kyverno 准入策略** —— 集群还在跑，PSA 是内置的，零依赖

`kind` 集群 `op-exp` 目前是**保留**状态，方便下次接着用。要清理执行：

```bash
~/.hermes/bin/kind delete cluster --name op-exp
```

---

## 相关

- [[K8s-Operator开发实战]] —— 理论出处，§4.2 骨架讲解、§6.1 实验步骤
- [[薄弱环节清单]] —— 本次关闭的 #6
- [[K8s-精通路线-总纲]] —— 第 6 章验收标准