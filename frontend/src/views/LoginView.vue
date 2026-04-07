<template>
  <div class="login-page">
    <div class="login-entry">
      <section class="login-hero">
        <div class="login-brand-card">
          <div class="login-hero-brand">
            <img class="login-hero-icon" src="/favicon.ico" alt="Cloudflare Purge" />
            <div>
              <p class="sidebar-caption">Cloudflare Purge</p>
              <h1 class="login-title">缓存清理平台</h1>
            </div>
          </div>
        </div>
      </section>

      <section class="login-form-wrap">
        <div class="panel login-container stack">
          <form class="stack" @submit.prevent="handleSubmit">
            <div>
              <label class="field-label" for="username">用户名</label>
              <input
                id="username"
                v-model.trim="form.username"
                class="input"
                name="username"
                autocomplete="username"
                placeholder="请输入用户名"
                data-testid="username-input"
              />
            </div>

            <div>
              <label class="field-label" for="password">密码</label>
              <input
                id="password"
                v-model="form.password"
                class="input"
                type="password"
                name="password"
                autocomplete="current-password"
                placeholder="请输入密码"
                data-testid="password-input"
              />
            </div>

            <p v-if="errorMessage" class="alert alert-error">{{ errorMessage }}</p>
            <button class="button button-primary login-submit" type="submit" :disabled="authStore.loading">
              {{ authStore.loading ? "登录中..." : "登录" }}
            </button>
          </form>
        </div>
      </section>
    </div>

  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from "vue";
import { useRouter } from "vue-router";
import { useAuthStore } from "../stores/auth";

const router = useRouter();
const authStore = useAuthStore();
const errorMessage = ref("");
const form = reactive({
  username: "",
  password: "",
});

async function handleSubmit(): Promise<void> {
  errorMessage.value = "";
  try {
    await authStore.login(form.username, form.password);
    await router.push({ name: "dashboard" });
  } catch (error) {
    errorMessage.value = error instanceof Error ? error.message : "登录失败";
  }
}
</script>
