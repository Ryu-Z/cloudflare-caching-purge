<template>
  <AppShell title="缓存清理控制台" :subtitle="subtitle">
    <div class="stack">
      <div v-if="message" :class="['alert', messageType === 'success' ? 'alert-success' : 'alert-error']">
        {{ message }}
      </div>

      <section class="overview-grid dashboard-filter-grid">
        <button
          type="button"
          :class="['panel', 'overview-card', 'overview-filter-card', { 'overview-filter-card-active': activeFilter === 'all' }]"
          @click="activeFilter = 'all'"
        >
          <span class="overview-label">全部规则</span>
          <strong class="overview-value">{{ items.length }}</strong>
          <p class="overview-desc">当前账号在控制台可查看和执行的缓存清理规则数量。</p>
        </button>
        <button
          type="button"
          :class="['panel', 'overview-card', 'overview-filter-card', { 'overview-filter-card-active': activeFilter === 'hostname' }]"
          @click="activeFilter = 'hostname'"
        >
          <span class="overview-label">Hostname 规则</span>
          <strong class="overview-value">{{ hostnameCount }}</strong>
          <p class="overview-desc">点击筛选整站或单个域名 Hostname 级缓存刷新规则。</p>
        </button>
        <button
          type="button"
          :class="['panel', 'overview-card', 'overview-filter-card', { 'overview-filter-card-active': activeFilter === 'prefix' }]"
          @click="activeFilter = 'prefix'"
        >
          <span class="overview-label">Prefix 规则</span>
          <strong class="overview-value">{{ prefixCount }}</strong>
          <p class="overview-desc">点击筛选目录、静态资源等前缀级缓存刷新规则。</p>
        </button>
        <div class="panel overview-card overview-card-emphasis dashboard-search-card">
          <span class="overview-label">搜索规则</span>
          <strong class="overview-value">{{ filteredItems.length }}</strong>
          <p class="overview-desc">按域名、显示名称、规则名、Zone ID 或清理目标实时筛选。</p>
          <input
            v-model.trim="searchKeyword"
            class="input dashboard-search-input"
            placeholder="搜索域名 / 规则 / Zone ID"
          />
        </div>
      </section>

      <div class="stack">
        <DomainCard
          v-for="item in filteredItems"
          :key="item.id"
          :item="item"
          :show-permissions="authStore.isAdmin"
          @purge="openDialog"
        />
      </div>

      <div v-if="filteredItems.length === 0" class="panel empty-state">
        <strong>{{ items.length === 0 ? "当前没有可执行的缓存清理项" : "没有匹配的缓存清理项" }}</strong>
        <p class="muted">
          {{
            items.length === 0
              ? "请管理员在缓存配置中分配缓存清理规则后再重试。"
              : "请切换筛选条件或调整搜索关键词后重试。"
          }}
        </p>
      </div>
    </div>

    <ConfirmDialog
      :open="dialogVisible"
      :title="dialogTitle"
      :description="dialogDescription"
      @cancel="closeDialog"
      @confirm="confirmPurge"
    />
  </AppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import AppShell from "../components/AppShell.vue";
import ConfirmDialog from "../components/ConfirmDialog.vue";
import DomainCard from "../components/DomainCard.vue";
import { getDomains, purge, type PurgeConfigItem } from "../api/domains";
import { useAuthStore } from "../stores/auth";

const authStore = useAuthStore();
const items = ref<PurgeConfigItem[]>([]);
const appName = ref("Cloudflare Caching Purge");
const message = ref("");
const messageType = ref<"success" | "error">("success");
const currentItem = ref<PurgeConfigItem | null>(null);
const dialogVisible = ref(false);
const activeFilter = ref<"all" | "hostname" | "prefix">("all");
const searchKeyword = ref("");

const subtitle = computed(
  () => (authStore.isAdmin ? `系统名称：${appName.value}。当前以管理员身份查看可操作缓存清理配置。` : ""),
);
const hostnameCount = computed(() => items.value.filter((item) => item.purgeType === "hostname").length);
const prefixCount = computed(() => items.value.filter((item) => item.purgeType === "prefix").length);
const filteredItems = computed(() => {
  const keyword = searchKeyword.value.trim().toLowerCase();

  return items.value.filter((item) => {
    if (activeFilter.value !== "all" && item.purgeType !== activeFilter.value) {
      return false;
    }
    if (!keyword) {
      return true;
    }

    const targets = [...(item.hostnames ?? []), ...(item.prefixes ?? [])].join(" ");
    const haystack = [item.domain, item.ruleLabel, item.ruleName, item.zoneId, item.purgeType, targets]
      .filter(Boolean)
      .join(" ")
      .toLowerCase();

    return haystack.includes(keyword);
  });
});
const dialogTitle = computed(() =>
  currentItem.value
    ? `确认执行 ${currentItem.value.ruleLabel}`
    : "确认执行缓存清理",
);
const dialogDescription = computed(() =>
  currentItem.value
    ? `将对域名 ${currentItem.value.domain} 执行规则 ${currentItem.value.ruleLabel}${
        currentItem.value.prefixes?.length
          ? `，本次会同时清理以下 Prefix：${currentItem.value.prefixes.join("、")}`
          : currentItem.value.hostnames?.length
            ? `，本次会同时清理以下 Hostname：${currentItem.value.hostnames.join("、")}`
          : ""
      }，请确认这是预期操作。`
    : "",
);

onMounted(async () => {
  await loadDomains();
});

async function loadDomains(): Promise<void> {
  try {
    const payload = await getDomains();
    items.value = payload.items;
    appName.value = payload.appName;
  } catch (error) {
    message.value = error instanceof Error ? error.message : "加载域名配置失败";
    messageType.value = "error";
  }
}

function openDialog(item: PurgeConfigItem): void {
  currentItem.value = item;
  dialogVisible.value = true;
}

function closeDialog(): void {
  dialogVisible.value = false;
  currentItem.value = null;
}

async function confirmPurge(): Promise<void> {
  if (!currentItem.value) {
    return;
  }
  try {
    await purge(currentItem.value.domain, currentItem.value.ruleName);
    message.value = `Purge 执行成功：${currentItem.value.domain} / ${currentItem.value.ruleLabel}`;
    messageType.value = "success";
  } catch (error) {
    message.value = error instanceof Error ? error.message : "Purge 执行失败";
    messageType.value = "error";
  } finally {
    dialogVisible.value = false;
    currentItem.value = null;
  }
}
</script>
