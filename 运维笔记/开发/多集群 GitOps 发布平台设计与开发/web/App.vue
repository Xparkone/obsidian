<script setup lang="ts">
import Inventory from "./Inventory.vue";
import { computed, ref, onMounted, watch } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
const api = "/api/v1/argocd/instances";
function blank() {
  return {
    cluster_count: 0,
    application_count: 0,
    last_success: "",
    last_attempt: "",
    collection_error: "",
    id: 0,
    config_version: 0,
    name: "",
    code: "",
    group_name: "",
    server_url: "",
    console_url: "",
    readonly_credential_id: "",
    deploy_credential_id: "",
    ca_certificate_id: "",
    tags: "",
    description: "",
    timeout_seconds: 15,
    check_interval: 60,
    max_concurrency: 3,
    enabled: true,
    health_status: "unknown",
    last_error: "",
    last_check_at: "",
  };
}
type Instance = ReturnType<typeof blank>;
const items = ref<Instance[]>([]),
  form = ref(blank()),
  open = ref(false),
  detail = ref<Instance>(),
  busy = ref(false),
  error = ref("");
const search = ref(""),
  group = ref(""),
  health = ref(""),
  enabled = ref(""),
  page = ref(1);
const states: Record<string, string> = {
  healthy: "连接正常",
  failed: "连接异常",
  unknown: "未检查",
};
const groups = computed(() => [
  ...new Set(items.value.map((i) => i.group_name)),
]);
const rows = computed(() =>
  items.value.filter(
    (i) =>
      (!group.value || i.group_name === group.value) &&
      (!health.value || (i.enabled && i.health_status === health.value)) &&
      (!enabled.value || String(i.enabled) === enabled.value) &&
      [i.name, i.code, i.server_url, i.tags]
        .join(" ")
        .toLowerCase()
        .includes(search.value.trim().toLowerCase()),
  ),
);
watch([search, group, health, enabled], () => (page.value = 1));
const counts = computed(() => [
  items.value.length,
  ...["healthy", "failed", "unknown"].map(
    (s) => items.value.filter((i) => i.enabled && i.health_status === s).length,
  ),
  items.value.filter((i) => !i.enabled).length,
]);
async function request(path = "", method = "GET", body?: unknown) {
  const r = await fetch(api + path, {
    method,
    headers: { "Content-Type": "application/json", "X-Console": "gitops" },
    body: JSON.stringify(body),
  });
  const data = await r.json();
  if (!r.ok) throw Error(data.error || "请求失败");
  return data;
}
async function load() {
  try {
    items.value = await request();
    if (detail.value)
      detail.value = items.value.find((x) => x.id === detail.value?.id);
    page.value = Math.min(
      page.value,
      Math.max(1, Math.ceil(rows.value.length / 10)),
    );
    error.value = "";
  } catch {
    error.value = "无法读取实例，请检查服务和数据库连接";
  }
}
onMounted(() => {
  load();
  setInterval(() => {
    if (!document.hidden && !busy.value && !open.value) load();
  }, 15000);
});
function edit(i = blank()) {
  form.value = { ...i };
  open.value = true;
}
function local(t: string) {
  return t ? new Date(t).toLocaleString("zh-CN", { hour12: false }) : "—";
}
async function run(op: string, i: Instance) {
  if (busy.value) return;
  if (op === "delete" || op === "disable") {
    try {
      await ElMessageBox.confirm(
        op === "delete"
          ? "删除后将归档配置，标识不可重复使用。"
          : "停用后将停止自动检查。",
        (op === "delete" ? "删除 " : "停用 ") + i.name,
        { confirmButtonText: "确认", cancelButtonText: "取消" },
      );
    } catch {
      return;
    }
  }
  busy.value = true;
  try {
    const id = "/" + i.id;
    if (op === "save") {
      await request(i.id ? id : "", i.id ? "PUT" : "POST", i);
      open.value = false;
      ElMessage.success("实例已保存");
    } else if (op === "test" || op === "preview") {
      const result = await request(
        op === "preview" ? "/test" : id + "/test",
        "POST",
        i,
      );
      result.error
        ? ElMessage.error(result.error)
        : ElMessage.success("已通过身份与应用列表读取检查");
    } else {
      await request(
        op === "delete" ? id : id + "/" + op,
        op === "delete" ? "DELETE" : "POST",
        { config_version: i.config_version },
      );
      ElMessage.success("操作已完成");
    }
  } catch (e) {
    ElMessage.error((e as Error).message);
  } finally {
    await load();
    busy.value = false;
  }
}
const extras = [
  "console_url",
  "tags",
  "readonly_credential_id",
  "deploy_credential_id",
  "ca_certificate_id",
  "description",
] as const;
const labels = [
  "控制台地址",
  "标签",
  "只读凭据引用",
  "发布凭据引用（预留）",
  "CA 证书引用",
  "备注",
];
</script>
<template>
  <header>
    <div><b>◈</b> 集群发布平台 <span> /　资源管理　 /　 Argo CD</span></div>
    <small>本机工作区</small>
  </header>
  <main>
    <section>
      <div>
        <h1>Argo CD 实例</h1>
        <p>管理集群发布入口，检查连接状态与只读访问权限。</p>
      </div>
      <el-button type="primary" size="large" @click="edit()"
        >＋ 新增实例</el-button
      >
    </section>
    <el-alert v-if="error" :title="error" type="error" :closable="false" />
    <div class="stats">
      <div
        v-for="(label, k) in [
          '实例总数',
          '连接正常',
          '连接异常',
          '待检查',
          '已停用',
        ]"
        :key="label"
      >
        <i
          :style="{
            background: ['#4464db', '#14a47d', '#df5861', '#e6a33a', '#94a0b2'][
              k
            ],
          }"
        ></i
        >{{ label }}<strong>{{ counts[k] }}</strong>
      </div>
    </div>
    <article>
      <div class="filters">
        <el-input
          clearable
          v-model="search"
          placeholder="搜索名称、标识、地址或标签"
        />
        <el-select clearable v-model="group" placeholder="全部分组"
          ><el-option v-for="g in groups" :key="g" :value="g"
        /></el-select>
        <el-select clearable v-model="health" placeholder="连接状态"
          ><el-option
            v-for="(label, key) in states"
            :key="key"
            :value="key"
            :label="label"
        /></el-select>
        <el-select clearable v-model="enabled" placeholder="启用状态"
          ><el-option value="true" label="已启用" /><el-option
            value="false"
            label="已停用"
        /></el-select>
        <el-button @click="load">刷新</el-button>
      </div>
      <el-table
        :data="rows.slice((page - 1) * 10, page * 10)"
        :header-cell-style="{ background: '#f6f8fc', color: '#51627e' }"
      >
        <el-table-column label="实例 / 标识" min-width="165"
          ><template #default="{ row }"
            ><el-button link type="primary" @click="detail = row">{{
              row.name
            }}</el-button
            ><small>{{ row.code }}</small></template
          ></el-table-column
        >
        <el-table-column
          label="分组"
          prop="group_name"
          min-width="96"
          show-overflow-tooltip
        />
        <el-table-column
          label="API 地址"
          prop="server_url"
          min-width="185"
          show-overflow-tooltip
        />
        <el-table-column label="连接状态" width="116"
          ><template #default="{ row }"
            ><el-tag
              :type="
                !row.enabled
                  ? 'info'
                  : row.health_status === 'healthy'
                    ? 'success'
                    : row.health_status === 'failed'
                      ? 'danger'
                      : 'warning'
              "
              >{{ row.enabled ? states[row.health_status] : "已停用" }}</el-tag
            ></template
          ></el-table-column
        >
        <el-table-column label="集群 / 应用" width="124"
          ><template #default="{ row }"
            ><el-button link type="primary" @click="detail = row">{{
              row.last_success
                ? row.cluster_count + " / " + row.application_count
                : "查看资源"
            }}</el-button
            ><small v-if="row.collection_error" style="color: #bc6112"
              >采集失败</small
            ></template
          ></el-table-column
        >
        <el-table-column label="最近检查" min-width="164"
          ><template #default="{ row }">{{
            local(row.last_check_at)
          }}</template></el-table-column
        >
        <el-table-column label="操作" width="238" fixed="right"
          ><template #default="{ row }">
            <el-button link type="primary" @click="edit(row)">编辑</el-button>
            <el-button
              link
              type="primary"
              :disabled="!row.enabled || busy"
              @click="run('test', row)"
              >测试连接</el-button
            >
            <el-button
              link
              @click="run(row.enabled ? 'disable' : 'enable', row)"
              >{{ row.enabled ? "停用" : "启用" }}</el-button
            >
            <el-button link type="danger" @click="run('delete', row)"
              >删除</el-button
            >
          </template></el-table-column
        >
        <template #empty
          ><div class="empty">
            <b>◇</b>
            <h3>
              {{
                error
                  ? "读取失败"
                  : items.length
                    ? "没有匹配的实例"
                    : "还没有接入 Argo CD"
              }}
            </h3>
            {{
              items.length
                ? "调整搜索条件后重试"
                : "通过右上角「新增实例」登记第一个 API 地址"
            }}
          </div></template
        >
      </el-table>
      <section class="foot">
        <span>共 {{ rows.length }} 个实例</span
        ><el-pagination
          v-model:current-page="page"
          :total="rows.length"
          layout="prev,pager,next"
        />
      </section>
    </article>
    <el-drawer
      v-model="open"
      :title="form.id ? '编辑实例' : '新增实例'"
      size="min(580px,100%)"
    >
      <el-form label-position="top"
        ><div class="pair">
          <el-form-item required label="实例名称"
            ><el-input v-model.trim="form.name" maxlength="128"
          /></el-form-item>
          <el-form-item required label="唯一标识"
            ><el-input
              v-model.trim="form.code"
              placeholder="argo-prod"
              :disabled="!!form.id"
          /></el-form-item>
          <el-form-item required label="所属分组"
            ><el-input v-model.trim="form.group_name" placeholder="生产环境"
          /></el-form-item>
          <el-form-item label="API 直连"
            ><el-switch v-model="form.enabled" active-text="启用"
          /></el-form-item>
        </div>
        <el-form-item required label="API 地址"
          ><el-input
            v-model.trim="form.server_url"
            placeholder="https://argo.example.com"
        /></el-form-item>
        <p>
          标识与引用以小写字母开头，仅含小写字母、数字、下划线和短横线。凭据只填引用名，切勿填写
          Token。
        </p>
        <div class="pair">
          <el-form-item
            v-for="(k, index) in extras"
            :label="labels[index]"
            :key="k"
            ><el-input v-model.trim="form[k]" maxlength="512"
          /></el-form-item>
          <el-form-item label="超时（秒）"
            ><el-input-number v-model="form.timeout_seconds" :min="1" :max="60"
          /></el-form-item>
          <el-form-item label="检查周期（秒）"
            ><el-input-number
              v-model="form.check_interval"
              :min="30"
              :max="86400"
          /></el-form-item>
          <el-form-item label="最大并发（预留）"
            ><el-input-number v-model="form.max_concurrency" :min="1" :max="50"
          /></el-form-item>
        </div>
      </el-form>
      <template #footer
        ><el-button @click="open = false">取消</el-button
        ><el-button :disabled="busy" @click="run('preview', form)"
          >测试连接</el-button
        ><el-button type="primary" :loading="busy" @click="run('save', form)"
          >保存实例</el-button
        ></template
      >
    </el-drawer>
    <el-dialog
      :model-value="!!detail"
      @close="detail = undefined"
      destroy-on-close
      :title="detail?.name + ' · 资源详情'"
      top="6vh"
      width="min(1130px,95%)"
      ><template v-if="detail">
        <Inventory :instance="detail" :request="request" :reload="load"
          ><h3>{{ detail.name }} · {{ detail.code }}</h3>
          <p>{{ detail.group_name }} / 配置版本 {{ detail.config_version }}</p>
          <p>{{ detail.server_url }}</p>
          <el-alert
            v-if="detail.last_error"
            :title="detail.last_error"
            type="error"
            :closable="false"
          />
          <p v-for="(k, i) in extras" :key="k">
            {{ labels[i] }}　{{ detail[k] || "—" }}
          </p>
          <p>最近检查　{{ local(detail.last_check_at) }}</p></Inventory
        ></template
      ></el-dialog
    >
  </main>
</template>
<style>
:root {
  font:
    14px "PingFang SC",
    sans-serif;
  color: #172944;
  background: #f4f7fb;
  --el-color-primary: #345ad6;
}
header,
section,
.filters,
.stats div {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
header {
  background: #11243e;
  color: white;
  padding: 0 5%;
  height: 66px;
  font-weight: 600;
  font-size: 17px;
}
header b {
  color: #79decd;
  font-size: 26px;
  vertical-align: middle;
  margin-right: 10px;
}
header span,
header small {
  font-size: 13px;
  font-weight: 400;
  color: #bbccdf;
  margin-left: 16px;
}
main {
  width: 90%;
  max-width: 1460px;
  margin: 42px auto;
}
h1 {
  margin: 0;
  font-size: 29px;
}
p,
small,
.foot,
.empty {
  color: #677993;
  line-height: 1.65;
  overflow-wrap: anywhere;
}
small {
  display: block;
}
.stats,
.pair {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 16px;
  margin: 20px 0;
}
.stats div,
article {
  background: white;
  border: 1px solid #e2e8f2;
  border-radius: 13px;
  box-shadow: 0 3px 8px #18294304;
}
.stats div {
  padding: 21px;
  gap: 10px;
  color: #52637b;
}
.stats strong {
  margin-left: auto;
  font-size: 26px;
  color: #172944;
}
i {
  width: 9px;
  height: 9px;
  border-radius: 50%;
}
.filters,
.foot {
  padding: 20px;
  gap: 14px;
}
.filters .el-select {
  max-width: 166px;
}
.empty {
  padding: 70px 0;
}
.empty b {
  color: #5271dc;
  font-size: 46px;
}
.empty h3 {
  margin: 6px;
  color: #253957;
}
.pair {
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 14px;
  margin: 0;
}
.el-drawer__header {
  margin-bottom: 6px;
}
@media (max-width: 950px) {
  .stats {
    grid-template-columns: repeat(2, 1fr);
  }
  .filters {
    flex-wrap: wrap;
  }
  .filters .el-select {
    width: 43%;
  }
  header span {
    display: none;
  }
  .pair {
    grid-template-columns: 1fr;
  }
  section {
    gap: 12px;
  }
}
</style>
