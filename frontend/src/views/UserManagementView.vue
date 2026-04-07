<template>
  <AppShell title="用户管理" subtitle="管理员可维护登录账号、角色和密码信息。">
    <div class="stack">
      <div v-if="message" :class="['alert', messageType === 'success' ? 'alert-success' : 'alert-error']">
        {{ message }}
      </div>

      <section class="overview-grid">
        <article class="panel overview-card">
          <span class="overview-label">账号数量</span>
          <strong class="overview-value">{{ userForms.length }}</strong>
          <p class="overview-desc">用于登录并执行缓存清理或配置维护的用户数量。</p>
        </article>
        <article class="panel overview-card">
          <span class="overview-label">管理员</span>
          <strong class="overview-value">{{ adminCount }}</strong>
          <p class="overview-desc">拥有完整规则视图和后台维护能力的账号数量。</p>
        </article>
        <article class="panel overview-card">
          <span class="overview-label">普通用户</span>
          <strong class="overview-value">{{ normalUserCount }}</strong>
          <p class="overview-desc">仅可查看被授权缓存规则并执行清理的账号数量。</p>
        </article>
        <article class="panel overview-card overview-card-emphasis">
          <span class="overview-label">已分配权限账号</span>
          <strong class="overview-value">{{ assignedUserCount }}</strong>
          <p class="overview-desc">至少被显式分配过一条缓存规则执行权限的账号数量。</p>
        </article>
      </section>

      <section class="panel config-panel stack">
        <div class="section-header section-header-bordered">
          <div>
            <h2 class="section-title">新增账号</h2>
            <p class="muted">新增普通用户后，请前往缓存配置为其分配可执行规则。</p>
          </div>
        </div>

        <div class="config-form-grid">
          <label class="field">
            <span class="field-label">用户名</span>
            <input v-model.trim="newUser.username" class="input" placeholder="operator-a" />
          </label>
          <label class="field">
            <span class="field-label">角色</span>
            <select v-model="newUser.role" class="input">
              <option value="user">user</option>
              <option value="admin">admin</option>
            </select>
          </label>
          <label class="field">
            <span class="field-label">密码</span>
            <input v-model.trim="newUser.password" class="input" type="password" placeholder="请输入密码" />
          </label>
          <label class="field">
            <span class="field-label">Lark ID</span>
            <input v-model.trim="newUser.larkUserId" class="input" placeholder="ou_xxx 或 user_xxx" />
          </label>
        </div>

        <div class="modal-actions">
          <button class="button button-primary" type="button" @click="handleCreateUser">
            新增账号
          </button>
        </div>
      </section>

      <section class="panel config-panel stack">
        <div class="section-header section-header-bordered">
          <div>
            <h2 class="section-title">账号列表</h2>
            <p class="muted">此页面只维护账号本身；规则授权请在缓存配置中操作。</p>
          </div>
        </div>

        <div v-if="userForms.length === 0" class="empty-state">
          <strong>暂无账号数据</strong>
        </div>

        <div v-for="item in userForms" :key="item.id" class="user-editor stack">
          <div class="editor-summary">
            <div>
              <strong class="editor-title">{{ item.username }}</strong>
              <p class="muted">
                {{ item.role === "admin" ? "管理员默认可查看全部缓存规则。" : `已授权规则 ${item.authorizedConfigCount} 条。` }}
              </p>
            </div>
            <span :class="['tag', item.role === 'admin' ? 'tag-success' : 'tag-info']">
              {{ item.role === "admin" ? "管理员" : "普通用户" }}
            </span>
          </div>

          <div class="config-form-grid">
            <label class="field">
              <span class="field-label">用户名</span>
              <input v-model.trim="item.username" class="input" />
            </label>
            <label class="field">
              <span class="field-label">角色</span>
              <select v-model="item.role" class="input">
                <option value="user">user</option>
                <option value="admin">admin</option>
              </select>
            </label>
            <label class="field">
              <span class="field-label">新密码</span>
              <input v-model.trim="item.password" class="input" type="password" placeholder="留空表示不修改" />
            </label>
            <label class="field">
              <span class="field-label">Lark ID</span>
              <input v-model.trim="item.larkUserId" class="input" placeholder="留空则回退默认 @ 人员" />
            </label>
          </div>

          <div class="modal-actions">
            <button class="button button-primary" type="button" @click="handleSaveUser(item)">
              保存账号
            </button>
            <button class="button button-danger" type="button" @click="handleDeleteUser(item.id)">
              删除账号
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
  createUser,
  deleteUser,
  getConfigCenter,
  updateUser,
  type SaveUserRequest,
} from "../api/config-center";
import type { PurgeConfigItem } from "../api/domains";
import AppShell from "../components/AppShell.vue";

interface UserForm extends SaveUserRequest {
  id: number;
  password: string;
  authorizedConfigCount: number;
}

const message = ref("");
const messageType = ref<"success" | "error">("success");
const userForms = ref<UserForm[]>([]);
const newUser = reactive({
  username: "",
  password: "",
  role: "user" as "admin" | "user",
  larkUserId: "",
});

const adminCount = computed(() => userForms.value.filter((item) => item.role === "admin").length);
const normalUserCount = computed(() => userForms.value.filter((item) => item.role === "user").length);
const assignedUserCount = computed(() =>
  userForms.value.filter((item) => item.role === "user" && item.authorizedConfigCount > 0).length,
);

onMounted(async () => {
  await loadData();
});

async function loadData(): Promise<void> {
  try {
    const payload = await getConfigCenter();
    userForms.value = payload.users.map((item) => mapUserToForm(item, payload.items));
  } catch (error) {
    showMessage(error, "error");
  }
}

function mapUserToForm(item: AuthUser, configs: PurgeConfigItem[]): UserForm {
  return {
    id: item.id,
    username: item.username,
    role: item.role,
    larkUserId: item.larkUserId ?? "",
    password: "",
    authorizedConfigCount: configs.filter((config) => (config.allowedUsers ?? []).includes(item.username)).length,
  };
}

async function handleCreateUser(): Promise<void> {
  try {
    await createUser({
      username: newUser.username.trim(),
      password: newUser.password.trim(),
      role: newUser.role,
      larkUserId: newUser.larkUserId.trim(),
    });
    newUser.username = "";
    newUser.password = "";
    newUser.role = "user";
    newUser.larkUserId = "";
    showMessage("账号已新增", "success");
    await loadData();
  } catch (error) {
    showMessage(error, "error");
  }
}

async function handleSaveUser(item: UserForm): Promise<void> {
  try {
    await updateUser({
      id: item.id,
      username: item.username.trim(),
      password: item.password.trim(),
      role: item.role,
      larkUserId: item.larkUserId.trim(),
    });
    showMessage(`账号 ${item.username} 已保存`, "success");
    await loadData();
  } catch (error) {
    showMessage(error, "error");
  }
}

async function handleDeleteUser(id: number): Promise<void> {
  try {
    await deleteUser(id);
    showMessage("账号已删除", "success");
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
