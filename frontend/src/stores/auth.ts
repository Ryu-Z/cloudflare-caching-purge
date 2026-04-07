import { computed, ref } from "vue";
import { defineStore } from "pinia";
import { getCurrentUser, login as loginApi, type AuthUser } from "../api/auth";
import { clearToken, clearUser, getToken, getUser, setToken, setUser } from "../utils/storage";

export const useAuthStore = defineStore("auth", () => {
  const token = ref(getToken());
  const user = ref<AuthUser | null>(getUser());
  const loading = ref(false);
  const initializing = ref(false);

  const isAuthenticated = computed(() => token.value.length > 0);
  const isAdmin = computed(() => user.value?.role === "admin");

  async function login(username: string, password: string): Promise<void> {
    loading.value = true;
    try {
      const payload = await loginApi(username, password);
      token.value = payload.token;
      user.value = payload.user;
      setToken(payload.token);
      setUser(payload.user);
    } finally {
      loading.value = false;
    }
  }

  async function ensureUserLoaded(): Promise<void> {
    if (!token.value || user.value || initializing.value) {
      return;
    }
    initializing.value = true;
    try {
      const currentUser = await getCurrentUser();
      user.value = currentUser;
      setUser(currentUser);
    } catch {
      logout();
    } finally {
      initializing.value = false;
    }
  }

  function logout(): void {
    token.value = "";
    user.value = null;
    clearToken();
    clearUser();
  }

  return {
    token,
    user,
    loading,
    initializing,
    isAuthenticated,
    isAdmin,
    login,
    ensureUserLoaded,
    logout,
  };
});
