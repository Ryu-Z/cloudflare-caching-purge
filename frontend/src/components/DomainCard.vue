<template>
  <section class="panel purge-row">
    <div class="purge-row-main">
      <div class="purge-row-header">
        <div class="purge-row-heading">
          <p class="purge-row-caption">缓存清理规则</p>
          <h2 class="domain-title">{{ item.ruleLabel }}</h2>
          <p class="purge-row-summary">{{ item.domain }} | {{ purgeTypeLabel }}</p>
        </div>
        <div class="purge-row-tags">
          <span class="tag tag-info">{{ item.ruleName }}</span>
          <span :class="['tag', item.purgeType === 'hostname' ? 'tag-success' : 'tag-prefix']">
            {{ purgeTypeLabel }}
          </span>
        </div>
      </div>

      <div class="purge-row-details">
        <div class="purge-detail-card">
          <span class="detail-label">配置标识</span>
          <div class="purge-detail-block">
            <div>
              <span class="purge-detail-name">域名</span>
              <strong>{{ item.domain }}</strong>
            </div>
            <div>
              <span class="purge-detail-name">Zone ID</span>
              <strong class="purge-mono">{{ item.zoneId }}</strong>
            </div>
          </div>
        </div>

        <div class="purge-detail-card purge-detail-card-wide">
          <span class="detail-label">{{ targetLabel }}</span>
          <ul class="purge-target-list">
            <li v-for="target in targetItems" :key="target" class="purge-target-item">
              <span class="purge-target-bullet" />
              <span class="purge-target-text">{{ target }}</span>
            </li>
          </ul>
        </div>

        <div v-if="showPermissions" class="purge-detail-card">
          <span class="detail-label">授权范围</span>
          <div class="purge-detail-block">
            <div>
              <span class="purge-detail-name">可执行账号</span>
              <strong>{{ allowedUsers.length ? allowedUsers.join("、") : "仅管理员" }}</strong>
            </div>
            <div>
              <span class="purge-detail-name">目标数量</span>
              <strong>{{ targetItems.length }} 项</strong>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="purge-row-actions">
      <p class="purge-action-hint">确认后将立即向 Cloudflare 发起缓存清理请求。</p>
      <button class="button button-primary" type="button" @click="$emit('purge', item)">
        执行清理
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from "vue";
import type { PurgeConfigItem } from "../api/domains";

const props = defineProps<{
  item: PurgeConfigItem;
  showPermissions?: boolean;
}>();

const allowedUsers = computed(() => props.item.allowedUsers ?? []);
const purgeTypeLabel = computed(() =>
  props.item.purgeType === "hostname" ? "Hostname 清理" : "Prefix 清理",
);
const targetLabel = computed(() =>
  props.item.purgeType === "hostname" ? "清理 Hostname" : "清理 Prefix",
);
const targetItems = computed(() =>
  props.item.purgeType === "hostname"
    ? props.item.hostnames ?? []
    : props.item.prefixes ?? [],
);

defineEmits<{
  purge: [item: PurgeConfigItem];
}>();
</script>
