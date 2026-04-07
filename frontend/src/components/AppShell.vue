<template>
  <div class="app-layout">
    <aside class="panel app-sidebar">
      <div class="sidebar-brand">
        <div class="sidebar-brand-mark">
          <img class="sidebar-brand-icon" src="/favicon.ico" alt="Cloudflare Purge" />
          <div>
            <p class="sidebar-caption">Cloudflare Purge</p>
            <h1 class="sidebar-title">缓存清理平台</h1>
          </div>
        </div>
      </div>
      <div class="sidebar-group">
        <p class="sidebar-group-title">工作台</p>
        <nav class="sidebar-nav">
          <RouterLink class="sidebar-link" to="/">控制台</RouterLink>
          <RouterLink class="sidebar-link" to="/logs">操作日志</RouterLink>
        </nav>
      </div>
      <div v-if="authStore.isAdmin" class="sidebar-group">
        <p class="sidebar-group-title">管理</p>
        <nav class="sidebar-nav">
          <RouterLink class="sidebar-link" to="/cache-configs">缓存配置</RouterLink>
          <RouterLink class="sidebar-link" to="/users">用户管理</RouterLink>
        </nav>
      </div>
    </aside>

    <main class="page-shell">
      <div class="panel page-header page-header-panel">
        <div class="page-header-main">
          <p class="page-header-caption">Cloudflare CMDB Style Console</p>
          <h1 class="brand-title">{{ title }}</h1>
          <p class="brand-subtitle">{{ subtitle }}</p>
        </div>
        <div class="page-header-aside">
          <span class="tag tag-muted">{{ currentSection }}</span>
          <span class="tag tag-info">Cloudflare</span>
          <details class="user-menu">
            <summary class="user-menu-trigger">
              <span class="user-menu-name">{{ authStore.user?.username || "-" }}</span>
            </summary>
            <div class="panel user-menu-popover">
              <p class="user-menu-label">当前登录账号</p>
              <strong class="user-menu-account">{{ authStore.user?.username || "-" }}</strong>
              <div class="user-menu-tags">
                <span :class="['tag', authStore.isAdmin ? 'tag-success' : 'tag-info']">
                  {{ authStore.isAdmin ? "管理员" : "普通用户" }}
                </span>
                <span class="tag tag-muted">在线控制台</span>
              </div>
              <button class="button button-secondary user-menu-logout" type="button" @click="handleLogout">
                退出登录
              </button>
            </div>
          </details>
        </div>
      </div>
      <div class="page-content">
        <slot />
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import { useAuthStore } from "../stores/auth";

defineProps<{
  title: string;
  subtitle: string;
}>();

const authStore = useAuthStore();
const route = useRoute();
const router = useRouter();
const currentSection = computed(() => {
  if (route.name === "logs") {
    return "审计日志";
  }
  if (route.name === "cache-configs") {
    return "缓存配置";
  }
  if (route.name === "users") {
    return "用户管理";
  }
  return "缓存控制台";
});

function handleLogout(): void {
  authStore.logout();
  router.push({ name: "login" });
}
</script>
