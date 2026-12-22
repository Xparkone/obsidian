<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { ElMessage } from "element-plus";
type Item = Record<string, string | boolean>;
const props = defineProps<{
  instance: {
    id: number;
    enabled: boolean;
    last_success: string;
    last_attempt: string;
    collection_error: string;
    readonly_credential_id: string;
  };
  request: (path: string, method?: string) => Promise<any>;
  reload: () => Promise<void>;
}>();
const clusters = ref<Item[]>([]),
  apps = ref<Item[]>([]),
  tab = ref("applications"),
  query = ref(""),
  status = ref(""),
  page = ref(1);
const loading = ref(false),
  refreshing = ref(false),
  error = ref("");
const list = computed(() =>
  tab.value === "applications" ? apps.value : clusters.value,
);
const selected = ref("");
const counts = computed(() => {
  const m = new Map<string, number>();
  for (const a of apps.value) {
    const k = String(a.cluster_id);
    m.set(k, (m.get(k) ?? 0) + 1);
  }
  return m;
});
function filterCluster(id: string) {
  selected.value = id;
  tab.value = "applications";
}
watch(selected, () => (page.value = 1));
const options = computed(() =>
  Array.from(
    new Set(
      list.value
        .flatMap((r) => [r.health_status, r.sync_status, r.connection_status])
        .filter(Boolean)
        .map(String),
    ),
  ),
);
const filtered = computed(() =>
  list.value.filter(
    (r) =>
      (tab.value !== "applications" ||
        !selected.value ||
        r.cluster_id === selected.value) &&
      (!status.value ||
        [r.health_status, r.sync_status, r.connection_status].includes(
          status.value,
        )) &&
      Object.values(r)
        .join(" ")
        .toLowerCase()
        .includes(query.value.trim().toLowerCase()),
  ),
);
watch(tab, () => {
  if (tab.value !== "applications") selected.value = "";
  query.value = "";
  status.value = "";
});
watch([query, status, tab, list], () => (page.value = 1));
function local(t: string) {
  return t ? new Date(t).toLocaleString("zh-CN", { hour12: false }) : "暂无";
}
function tone(s: unknown) {
  return ["Healthy", "Synced", "Successful"].includes(String(s))
    ? "success"
    : ["Degraded", "Failed", "Missing"].includes(String(s))
      ? "danger"
      : s === "Unknown" || !s
        ? "info"
        : "warning";
}
let epoch = 0;
watch(
  () => [props.instance.id, props.instance.last_success].join(":"),
  async () => {
    const n = ++epoch;
    const id = props.instance.id;
    error.value = "";
    clusters.value = [];
    apps.value = [];
    if (!props.instance.last_success) {
      loading.value = false;
      return;
    }
    loading.value = true;
    try {
      const [a, b] = await Promise.all(
        ["clusters", "applications"].map((k) =>
          props.request("/" + id + "/" + k),
        ),
      );
      if (n === epoch) {
        clusters.value = a;
        apps.value = b;
      }
    } catch {
      if (n === epoch) error.value = "读取资源失败，请重新打开详情";
    } finally {
      if (n === epoch) loading.value = false;
    }
  },
  { immediate: true },
);
async function refresh() {
  refreshing.value = true;
  try {
    const r = await props.request("/" + props.instance.id + "/refresh", "POST");
    if (r.error) ElMessage.error(r.error);
    else ElMessage.success("资源已更新");
  } catch (e) {
    ElMessage.error((e as Error).message);
  } finally {
    await props.reload();
    refreshing.value = false;
  }
}
</script>
<template>
  <section class="inventory">
    <div>
      最近成功　{{ local(instance.last_success) }}　·　最近尝试　{{
        local(instance.last_attempt)
      }}
    </div>
    <el-button
      type="primary"
      :disabled="!instance.enabled || !instance.readonly_credential_id"
      :loading="refreshing"
      @click="refresh"
      >立即采集</el-button
    >
  </section>
  <el-alert v-if="error" type="error" :title="error" :closable="false" />
  <el-alert
    v-else-if="
      !instance.enabled ||
      !instance.readonly_credential_id ||
      instance.collection_error
    "
    type="warning"
    :closable="false"
    :title="
      (!instance.enabled
        ? '已停用'
        : !instance.readonly_credential_id
          ? '请先配置只读凭据引用'
          : '采集失败 · ' + instance.collection_error) +
      (instance.last_success ? '，以下为上次成功结果' : '，尚无成功记录')
    "
  />
  <el-tabs v-model="tab"
    ><el-tab-pane
      :label="'应用 Application · ' + apps.length"
      name="applications" /><el-tab-pane
      :label="'集群 · ' + clusters.length"
      name="clusters" /><el-tab-pane label="实例配置" name="config"
  /></el-tabs>
  <slot v-if="tab === 'config'" />
  <template v-else>
    <div class="find">
      <el-input
        v-model="query"
        clearable
        placeholder="搜索名称、项目、地址、命名空间或版本"
      /><el-select clearable v-model="status" placeholder="全部状态"
        ><el-option v-for="s in options" :key="s" :value="s" /></el-select
      ><el-select
        v-if="tab === 'applications'"
        v-model="selected"
        clearable
        placeholder="全部集群"
      >
        <el-option
          v-for="c in clusters"
          :key="String(c.cluster_id)"
          :value="String(c.cluster_id)"
          :label="String(c.cluster_name || c.server)" />
        <el-option value="0" label="未关联集群"
      /></el-select>
    </div>
    <el-table
      :key="tab"
      v-loading="loading"
      :data="filtered.slice((page - 1) * 10, page * 10)"
      empty-text="暂无匹配资源"
    >
      <template v-if="tab === 'applications'">
        <el-table-column
          label="应用 / 所在命名空间"
          min-width="168"
          show-overflow-tooltip
          ><template #default="{ row }"
            ><b>{{ row.app_name }}</b
            ><small>{{ row.app_namespace || "—" }}</small></template
          ></el-table-column
        >
        <el-table-column
          label="项目"
          prop="project"
          min-width="100"
          show-overflow-tooltip
        />
        <el-table-column
          label="目标集群 / 命名空间"
          min-width="192"
          show-overflow-tooltip
          ><template #default="{ row }"
            >{{ row.destination_name || row.destination_server || "—"
            }}<small>{{ row.namespace || "—" }}</small></template
          ></el-table-column
        >
        <el-table-column
          v-for="k in ['sync_status', 'health_status']"
          :key="k"
          :label="k === 'sync_status' ? '同步' : '健康'"
          width="118"
          ><template #default="{ row }"
            ><el-tag :type="tone(row[k])">{{
              row[k] || "Unknown"
            }}</el-tag></template
          ></el-table-column
        >
        <el-table-column label="自动同步" width="86"
          ><template #default="{ row }">{{
            row.auto_sync ? "开启" : "关闭"
          }}</template></el-table-column
        >
        <el-table-column
          label="当前 Revision"
          prop="current_revision"
          min-width="142"
          show-overflow-tooltip
        />
      </template>
      <template v-else>
        <el-table-column label="集群名称" prop="cluster_name" min-width="145" />
        <el-table-column
          label="API Server"
          prop="server"
          min-width="250"
          show-overflow-tooltip
        />
        <el-table-column
          label="Kubernetes 版本"
          prop="kubernetes_version"
          min-width="150"
        />
        <el-table-column label="关联应用" width="115"
          ><template #default="{ row }"
            ><el-button
              link
              type="primary"
              @click="filterCluster(row.cluster_id)"
              >{{ counts.get(row.cluster_id) || 0 }} 个应用</el-button
            ></template
          ></el-table-column
        >
        <el-table-column label="连接状态" width="138"
          ><template #default="{ row }"
            ><el-tag :type="tone(row.connection_status)">{{
              row.connection_status || "Unknown"
            }}</el-tag></template
          ></el-table-column
        >
      </template></el-table
    >
    <section class="foot">
      共 {{ filtered.length }} 条<el-pagination
        v-model:current-page="page"
        :total="filtered.length"
        layout="prev,pager,next"
      />
    </section>
  </template>
</template>
<style scoped>
.inventory,
.find {
  display: flex;
  gap: 14px;
  align-items: center;
  margin: 14px 0;
  color: #546982;
  flex-wrap: wrap;
}
.find .el-input {
  max-width: 390px;
}
.find .el-select {
  width: 160px;
}
</style>
