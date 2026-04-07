<template>
  <AppShell title="操作日志" subtitle="按时间倒序查看最近一次 Cloudflare purge 审计记录。">
    <div class="stack">
      <section class="overview-grid overview-grid-logs">
        <article class="panel overview-card">
          <span class="overview-label">审计总记录</span>
          <strong class="overview-value">{{ total }}</strong>
          <p class="overview-desc">用于追踪缓存清理动作、执行账号和 Cloudflare 响应结果。</p>
        </article>
        <article class="panel overview-card">
          <span class="overview-label">当前页码</span>
          <strong class="overview-value">{{ page }}</strong>
          <p class="overview-desc">按时间倒序查看最近一次缓存清理审计日志。</p>
        </article>
        <article class="panel overview-card">
          <span class="overview-label">分页大小</span>
          <strong class="overview-value">{{ pageSize }}</strong>
          <p class="overview-desc">默认每页返回 10 条日志记录，可支撑常规值守排查。</p>
        </article>
      </section>

      <div class="panel logs-panel">
        <div class="logs-toolbar">
          <div>
            <h2 class="section-title">缓存清理审计日志</h2>
            <p class="muted">每条记录均包含执行人、规则、请求负载和 Cloudflare 返回。</p>
          </div>
          <div class="logs-toolbar-actions">
            <button class="button button-secondary" type="button" :disabled="page <= 1" @click="changePage(page - 1)">
              上一页
            </button>
            <button class="button button-secondary" type="button" :disabled="page * pageSize >= total" @click="changePage(page + 1)">
              下一页
            </button>
          </div>
        </div>

        <p v-if="errorMessage" class="alert alert-error">{{ errorMessage }}</p>

        <div class="table-wrap">
          <table class="cmdb-table">
            <thead>
              <tr>
                <th>时间</th>
                <th>操作人</th>
                <th>域名</th>
                <th>规则名称</th>
                <th>类型</th>
                <th>状态</th>
                <th>错误信息</th>
                <th>详情</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in logs" :key="item.id" :class="{ 'log-row-failed': item.status === 'failed' }">
                <td>{{ formatDateTime(item.createdAt) }}</td>
                <td>{{ item.operator }}</td>
                <td>{{ item.domain }}</td>
                <td>
                  <div class="log-rule">
                    <strong class="log-rule-label">{{ item.ruleLabel || item.ruleName }}</strong>
                    <span v-if="item.ruleLabel && item.ruleLabel !== item.ruleName" class="log-rule-name">
                      内部名: {{ item.ruleName }}
                    </span>
                  </div>
                </td>
                <td>
                  <div class="log-rule">
                    <strong class="log-rule-label">{{ formatPurgeType(item.purgeType) }}</strong>
                    <span class="log-rule-name">内部值: {{ item.purgeType }}</span>
                  </div>
                </td>
                <td>
                  <div class="log-rule">
                    <span :class="['tag', item.status === 'success' ? 'tag-success' : 'tag-failed']">
                      {{ formatStatus(item.status) }}
                    </span>
                    <span class="log-rule-name">内部值: {{ item.status }}</span>
                  </div>
                </td>
                <td>
                  <span class="error-text">{{ item.errorMessage || "-" }}</span>
                </td>
                <td>
                  <button class="button button-secondary detail-button" type="button" @click="openDetail(item)">
                    查看详情
                  </button>
                </td>
              </tr>
              <tr v-if="logs.length === 0">
                <td colspan="8" class="muted">暂无操作记录</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <div v-if="detailVisible && selectedLog" class="overlay" role="dialog" aria-modal="true">
      <div class="panel modal detail-modal">
        <div class="detail-header">
          <div>
            <h2 class="detail-title">{{ selectedLog.ruleLabel || selectedLog.ruleName }}</h2>
            <p class="muted">域名: {{ selectedLog.domain }} | 时间: {{ formatDateTime(selectedLog.createdAt) }}</p>
          </div>
          <div class="detail-header-actions">
            <span v-if="copyMessage" class="copy-message">{{ copyMessage }}</span>
            <button class="button button-secondary" type="button" @click="closeDetail">关闭</button>
          </div>
        </div>

        <div class="detail-grid">
          <div class="detail-card">
            <h3>基础信息</h3>
            <p><strong>操作人:</strong> {{ selectedLog.operator }}</p>
            <p><strong>规则内部名:</strong> {{ selectedLog.ruleName }}</p>
            <p><strong>类型:</strong> {{ formatPurgeType(selectedLog.purgeType) }} ({{ selectedLog.purgeType }})</p>
            <p><strong>状态:</strong> {{ formatStatus(selectedLog.status) }} ({{ selectedLog.status }})</p>
            <p><strong>错误信息:</strong> {{ selectedLog.errorMessage || "-" }}</p>
          </div>

          <div class="detail-card">
            <div class="detail-card-header">
              <h3>请求 Payload</h3>
              <button class="button button-secondary detail-copy-button" type="button" @click="copyText(selectedLog.payload, 'Payload')">
                复制
              </button>
            </div>
            <pre class="detail-pre">{{ formatDetailBlock(selectedLog.payload) }}</pre>
          </div>

          <div class="detail-card">
            <div class="detail-card-header">
              <h3>Cloudflare 响应</h3>
              <button class="button button-secondary detail-copy-button" type="button" @click="copyText(selectedLog.cfResponse, 'Cloudflare 响应')">
                复制
              </button>
            </div>
            <div v-if="parsedCfResponse" class="cf-summary">
              <p><strong>HTTP 状态码:</strong> {{ parsedCfResponse.statusCode ?? '-' }}</p>
              <p><strong>success:</strong> {{ formatBoolean(parsedCfResponse.success) }}</p>
              <p><strong>message:</strong> {{ parsedCfResponse.message || '-' }}</p>
              <p><strong>errors:</strong> {{ formatErrors(parsedCfResponse.errors) }}</p>
            </div>
            <pre class="detail-pre">{{ formatDetailBlock(selectedLog.cfResponse) }}</pre>
          </div>
        </div>
      </div>
    </div>
  </AppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import AppShell from "../components/AppShell.vue";
import { getLogs, type LogItem } from "../api/logs";
import { formatDateTime } from "../utils/format";

const logs = ref<LogItem[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const errorMessage = ref("");
const selectedLog = ref<LogItem | null>(null);
const detailVisible = ref(false);
const copyMessage = ref("");

onMounted(async () => {
  await loadLogs();
});

async function loadLogs(): Promise<void> {
  errorMessage.value = "";
  try {
    const payload = await getLogs(page.value, pageSize.value);
    logs.value = payload.items;
    total.value = payload.total;
  } catch (error) {
    errorMessage.value = error instanceof Error ? error.message : "加载日志失败";
  }
}

async function changePage(nextPage: number): Promise<void> {
  page.value = nextPage;
  await loadLogs();
}

function openDetail(item: LogItem): void {
  selectedLog.value = item;
  detailVisible.value = true;
  copyMessage.value = "";
}

function closeDetail(): void {
  detailVisible.value = false;
  selectedLog.value = null;
  copyMessage.value = "";
}

function formatPurgeType(value: string): string {
  if (value === "hostname") {
    return "全站清理";
  }
  if (value === "prefix") {
    return "前缀清理";
  }
  return value;
}

function formatStatus(value: string): string {
  if (value === "success") {
    return "成功";
  }
  if (value === "failed") {
    return "失败";
  }
  return value;
}

function formatDetailBlock(value: string): string {
  if (!value) {
    return "-";
  }
  try {
    return JSON.stringify(JSON.parse(value), null, 2);
  } catch {
    return value;
  }
}

function parseJson(value: string): Record<string, unknown> | null {
  if (!value) {
    return null;
  }
  try {
    return JSON.parse(value) as Record<string, unknown>;
  } catch {
    return null;
  }
}

const parsedCfResponse = computed(() => parseJson(selectedLog.value?.cfResponse || ""));

async function copyText(value: string, label: string): Promise<void> {
  const content = value || "-";
  try {
    await navigator.clipboard.writeText(content);
    copyMessage.value = `${label} 已复制`;
  } catch {
    copyMessage.value = `${label} 复制失败，请手动复制`;
  }
  window.setTimeout(() => {
    copyMessage.value = "";
  }, 2000);
}

function formatBoolean(value: unknown): string {
  if (typeof value === "boolean") {
    return value ? "true" : "false";
  }
  return "-";
}

function formatErrors(value: unknown): string {
  if (!Array.isArray(value) || value.length === 0) {
    return "-";
  }
  return value
    .map((item) => {
      if (item && typeof item === "object") {
        const error = item as { code?: unknown; message?: unknown };
        return `${error.code ?? "-"}:${error.message ?? "-"}`;
      }
      return String(item);
    })
    .join(" | ");
}
</script>
