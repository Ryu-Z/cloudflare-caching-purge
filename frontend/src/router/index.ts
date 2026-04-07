import { createRouter, createWebHistory } from "vue-router";
import DashboardView from "../views/DashboardView.vue";
import CacheConfigsView from "../views/CacheConfigsView.vue";
import LoginView from "../views/LoginView.vue";
import LogsView from "../views/LogsView.vue";
import UserManagementView from "../views/UserManagementView.vue";
import { useAuthStore } from "../stores/auth";
import { pinia } from "../stores/pinia";
import { getToken } from "../utils/storage";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/login",
      name: "login",
      component: LoginView,
    },
    {
      path: "/",
      name: "dashboard",
      component: DashboardView,
      meta: { requiresAuth: true },
    },
    {
      path: "/logs",
      name: "logs",
      component: LogsView,
      meta: { requiresAuth: true },
    },
    {
      path: "/cache-configs",
      name: "cache-configs",
      component: CacheConfigsView,
      meta: { requiresAuth: true, requiresAdmin: true },
    },
    {
      path: "/users",
      name: "users",
      component: UserManagementView,
      meta: { requiresAuth: true, requiresAdmin: true },
    },
    {
      path: "/config-center",
      redirect: { name: "cache-configs" },
    },
  ],
});

router.beforeEach(async (to) => {
  const hasToken = Boolean(getToken());
  if (to.meta.requiresAuth && !hasToken) {
    return { name: "login" };
  }
  if (hasToken) {
    const authStore = useAuthStore(pinia);
    await authStore.ensureUserLoaded();
    if (!authStore.isAuthenticated) {
      return to.meta.requiresAuth ? { name: "login" } : true;
    }
    if (to.name === "login") {
      return { name: "dashboard" };
    }
    if (to.meta.requiresAdmin && !authStore.isAdmin) {
      return { name: "dashboard" };
    }
  }
  return true;
});

export default router;
