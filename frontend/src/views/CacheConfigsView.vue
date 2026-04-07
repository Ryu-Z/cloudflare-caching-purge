<template>
  <AppShell title="缓存配置" subtitle="管理员可维护缓存规则、目标列表和授权用户。">
    <div class="stack">
      <div v-if="message" :class="['alert', messageType === 'success' ? 'alert-success' : 'alert-error']">
        {{ message }}
      </div>

      <section class="overview-grid">
        <article class="panel overview-card">
          <span class="overview-label">缓存规则数</span>
          <strong class="overview-value">{{ configForms.length }}</strong>
          <p class="overview-desc">数据库内当前有效的缓存清理规则数量。</p>
        </article>
        <article class="panel overview-card">
          <span class="overview-label">Hostname 规则</span>
          <strong class="overview-value">{{ hostnameConfigCount }}</strong>
          <p class="overview-desc">适用于域名级清理，常见于全站刷新场景。</p>
        </article>
        <article class="panel overview-card">
          <span class="overview-label">Prefix 规则</span>
          <strong class="overview-value">{{ prefixConfigCount }}</strong>
          <p class="overview-desc">适用于目录级清理，适合静态资源或分段刷新。</p>
        </article>
        <article class="panel overview-card overview-card-emphasis">
          <span class="overview-label">已授权账号数</span>
          <strong class="overview-value">{{ authorizedUserCount }}</strong>
          <p class="overview-desc">在缓存规则中被显式分配执行权限的账号数量。</p>
        </article>
      </section>

      <section class="panel config-panel stack">
        <div class="section-header section-header-bordered">
          <div>
            <h2 class="section-title">新增缓存清理配置</h2>
            <p class="muted">配置保存在 SQLite 中，保存后控制台立即按授权关系生效。</p>
          </div>
          <button class="button button-secondary" type="button" @click="resetNewConfig">重置</button>
        </div>

        <div class="config-form-grid">
          <label class="field">
            <span class="field-label">域名</span>
            <input v-model.trim="newConfig.domain" class="input" placeholder="www.example.com" />
          </label>
          <label class="field">
            <span class="field-label">Zone ID</span>
            <input v-model.trim="newConfig.zoneId" class="input" placeholder="zone_xxx" />
          </label>
          <label class="field">
            <span class="field-label">规则名</span>
            <input v-model.trim="newConfig.ruleName" class="input" placeholder="purge-homepage" />
          </label>
          <label class="field">
            <span class="field-label">展示名称</span>
            <input v-model.trim="newConfig.ruleLabel" class="input" placeholder="首页缓存清理" />
          </label>
          <label class="field">
            <span class="field-label">类型</span>
            <select v-model="newConfig.purgeType" class="input">
              <option value="hostname">hostname</option>
              <option value="prefix">prefix</option>
            </select>
          </label>
          <div class="field">
            <span class="field-label">授权用户</span>
            <UserMultiSelect
              v-model="newConfig.allowedUsers"
              :options="userOptions"
              label="授权用户"
              placeholder="输入用户名进行筛选"
            />
          </div>
          <label class="field field-full">
            <span class="field-label">目标列表</span>
            <textarea
              v-model="newConfig.targetsText"
              class="input textarea"
              :placeholder="newConfig.purgeType === 'hostname' ? '每行一个 hostname' : '每行一个 prefix'"
            />
          </label>
        </div>

        <div class="modal-actions">
          <button class="button button-primary" type="button" @click="handleCreateConfig">
            新增配置
          </button>
        </div>
      </section>

      <section class="panel config-panel stack">
        <div class="section-header section-header-bordered">
          <div>
            <h2 class="section-title">缓存清理配置列表</h2>
            <p class="muted">管理员可直接修改域名、规则、目标列表和授权用户。</p>
          </div>
        </div>

        <div v-if="configForms.length === 0" class="empty-state">
          <strong>暂无缓存清理配置</strong>
        </div>

        <div v-for="item in configForms" :key="item.id" class="config-editor">
          <div class="config-form-grid">
            <label class="field">
              <span class="field-label">域名</span>
              <input v-model.trim="item.domain" class="input" />
            </label>
            <label class="field">
              <span class="field-label">Zone ID</span>
              <input v-model.trim="item.zoneId" class="input" />
            </label>
            <label class="field">
              <span class="field-label">规则名</span>
              <input v-model.trim="item.ruleName" class="input" />
            </label>
            <label class="field">
              <span class="field-label">展示名称</span>
              <input v-model.trim="item.ruleLabel" class="input" />
            </label>
            <label class="field">
              <span class="field-label">类型</span>
              <select v-model="item.purgeType" class="input">
                <option value="hostname">hostname</option>
                <option value="prefix">prefix</option>
              </select>
            </label>
            <div class="field">
              <span class="field-label">授权用户</span>
              <UserMultiSelect
                v-model="item.allowedUsers"
                :options="userOptions"
                label="授权用户"
                placeholder="输入用户名进行筛选"
              />
            </div>
            <label class="field field-full">
              <span class="field-label">目标列表</span>
              <textarea v-model="item.targetsText" class="input textarea" />
            </label>
          </div>

          <div class="modal-actions">
            <button class="button button-primary" type="button" @click="handleSaveConfig(item)">
              保存配置
            </button>
            <button class="button button-danger" type="button" @click="handleDeleteConfig(item.id)">
              删除配置
            </button>
          </div>
        </div>
      </section>
    </div>
  </AppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import type { AuthUser } from "../api/auth";
import {
  createPurgeConfig,
  deletePurgeConfig,
  getConfigCenter,
  updatePurgeConfig,
  type SavePurgeConfigRequest,
} from "../api/config-center";
import type { PurgeConfigItem } from "../api/domains";
import AppShell from "../components/AppShell.vue";
import UserMultiSelect from "../components/UserMultiSelect.vue";

interface ConfigForm extends SavePurgeConfigRequest {
  id: number;
  targetsText: string;
}

const message = ref("");
const messageType = ref<"success" | "error">("success");
const configForms = ref<ConfigForm[]>([]);
const users = ref<AuthUser[]>([]);
const newConfig = reactive({
  domain: "",
  zoneId: "",
  ruleName: "",
  ruleLabel: "",
  purgeType: "hostname" as "hostname" | "prefix",
  targetsText: "",
  allowedUsers: [] as string[],
});

const hostnameConfigCount = computed(() => configForms.value.filter((item) => item.purgeType === "hostname").length);
const prefixConfigCount = computed(() => configForms.value.filter((item) => item.purgeType === "prefix").length);
const userOptions = computed(() =>
  users.value
    .filter((item) => item.role === "user")
    .map((item) => item.username)
    .sort((left, right) => left.localeCompare(right)),
);
const authorizedUserCount = computed(() => {
  const users = new Set<string>();
  for (const item of configForms.value) {
    for (const username of item.allowedUsers ?? []) {
      users.add(username);
    }
  }
  return users.size;
});

onMounted(async () => {
  await loadData();
});

async function loadData(): Promise<void> {
  try {
    const payload = await getConfigCenter();
    users.value = payload.users;
    configForms.value = payload.items.map(mapConfigToForm);
  } catch (error) {
    showMessage(error, "error");
  }
}

function mapConfigToForm(item: PurgeConfigItem): ConfigForm {
  const hostnames = item.hostnames ?? [];
  const prefixes = item.prefixes ?? [];
  const allowedUsers = item.allowedUsers ?? [];
  const targets = item.purgeType === "hostname" ? hostnames : prefixes;
  return {
    id: item.id,
    domain: item.domain,
    zoneId: item.zoneId,
    ruleName: item.ruleName,
    ruleLabel: item.ruleLabel,
    purgeType: item.purgeType,
    hostnames: [...hostnames],
    prefixes: [...prefixes],
    allowedUsers: [...allowedUsers],
    targetsText: targets.join("\n"),
  };
}

function normalizeLines(value: string): string[] {
  return value
    .split(/[\n,]/)
    .map((item) => item.trim())
    .filter(Boolean);
}

function buildConfigPayload(form: ConfigForm | typeof newConfig): SavePurgeConfigRequest {
  const targets = normalizeLines(form.targetsText);
  return {
    id: "id" in form ? form.id : undefined,
    domain: form.domain.trim(),
    zoneId: form.zoneId.trim(),
    ruleName: form.ruleName.trim(),
    ruleLabel: form.ruleLabel.trim(),
    purgeType: form.purgeType,
    hostnames: form.purgeType === "hostname" ? targets : [],
    prefixes: form.purgeType === "prefix" ? targets : [],
    allowedUsers: [...form.allowedUsers],
  };
}

function resetNewConfig(): void {
  newConfig.domain = "";
  newConfig.zoneId = "";
  newConfig.ruleName = "";
  newConfig.ruleLabel = "";
  newConfig.purgeType = "hostname";
  newConfig.targetsText = "";
  newConfig.allowedUsers = [];
}

async function handleCreateConfig(): Promise<void> {
  try {
    await createPurgeConfig(buildConfigPayload(newConfig));
    resetNewConfig();
    showMessage("缓存清理配置已新增", "success");
    await loadData();
  } catch (error) {
    showMessage(error, "error");
  }
}

async function handleSaveConfig(item: ConfigForm): Promise<void> {
  try {
    await updatePurgeConfig(buildConfigPayload(item));
    showMessage(`配置 ${item.ruleLabel} 已保存`, "success");
    await loadData();
  } catch (error) {
    showMessage(error, "error");
  }
}

async function handleDeleteConfig(id: number): Promise<void> {
  try {
    await deletePurgeConfig(id);
    showMessage("缓存清理配置已删除", "success");
    await loadData();
  } catch (error) {
    showMessage(error, "error");
  }
}

function showMessage(error: unknown, type: "success" | "error"): void {
  messageType.value = type;
  message.value = typeof error === "string" ? error : error instanceof Error ? error.message : "操作失败";
}
</script>
