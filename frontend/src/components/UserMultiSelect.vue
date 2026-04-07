<template>
  <div class="user-select" @keydown="handleKeydown">
    <div class="input user-select-input-wrap" :class="{ 'user-select-input-wrap-active': open }">
      <div v-if="modelValue.length > 0" class="user-select-tags">
        <span v-for="username in modelValue" :key="username" class="tag tag-info user-select-tag">
          <span>{{ username }}</span>
          <button type="button" class="user-select-tag-remove" @click.stop="removeUser(username)">
            ×
          </button>
        </span>
      </div>
      <input
        v-model.trim="query"
        :aria-label="label"
        class="user-select-input"
        :placeholder="modelValue.length === 0 ? placeholder : '继续输入筛选用户'"
        @focus="open = true"
        @blur="handleBlur"
      />
    </div>

    <div v-if="open && filteredOptions.length > 0" class="panel user-select-dropdown">
      <button
        v-for="username in filteredOptions"
        :key="username"
        type="button"
        class="user-select-option"
        @mousedown.prevent="selectUser(username)"
      >
        {{ username }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";

const props = withDefaults(
  defineProps<{
    modelValue: string[];
    options: string[];
    label?: string;
    placeholder?: string;
  }>(),
  {
    label: "授权用户",
    placeholder: "输入用户名进行筛选",
  },
);

const emit = defineEmits<{
  "update:modelValue": [value: string[]];
}>();

const query = ref("");
const open = ref(false);

const filteredOptions = computed(() => {
  const keyword = query.value.trim().toLowerCase();
  return props.options.filter((item) => {
    if (props.modelValue.includes(item)) {
      return false;
    }
    if (!keyword) {
      return true;
    }
    return item.toLowerCase().includes(keyword);
  });
});

function selectUser(username: string): void {
  if (props.modelValue.includes(username)) {
    query.value = "";
    open.value = false;
    return;
  }
  emit("update:modelValue", [...props.modelValue, username]);
  query.value = "";
  open.value = false;
}

function removeUser(username: string): void {
  emit(
    "update:modelValue",
    props.modelValue.filter((item) => item !== username),
  );
}

function commitQuery(): void {
  const keyword = query.value.trim();
  if (!keyword) {
    return;
  }

  const exactMatch = props.options.find((item) => item.toLowerCase() === keyword.toLowerCase());
  if (exactMatch) {
    selectUser(exactMatch);
    return;
  }

  const tokenMatches = keyword
    .split(/[,\n]/)
    .map((item) => item.trim())
    .filter(Boolean)
    .map((token) => props.options.find((item) => item.toLowerCase() === token.toLowerCase()))
    .filter((item): item is string => Boolean(item))
    .filter((item) => !props.modelValue.includes(item));

  if (tokenMatches.length > 0) {
    emit("update:modelValue", [...props.modelValue, ...tokenMatches]);
    query.value = "";
  }
}

function handleBlur(): void {
  commitQuery();
  window.setTimeout(() => {
    open.value = false;
  }, 120);
}

function handleKeydown(event: KeyboardEvent): void {
  if (event.key === "Enter") {
    event.preventDefault();
    if (filteredOptions.value.length > 0) {
      selectUser(filteredOptions.value[0]);
      return;
    }
    commitQuery();
    open.value = false;
    return;
  }

  if (event.key === "Backspace" && !query.value && props.modelValue.length > 0) {
    removeUser(props.modelValue[props.modelValue.length - 1]);
  }
}
</script>
