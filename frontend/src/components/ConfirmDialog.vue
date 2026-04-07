<template>
  <div v-if="open" class="overlay" role="dialog" aria-modal="true">
    <div class="panel modal">
      <h2>{{ title }}</h2>
      <p class="muted">{{ description }}</p>
      <div class="modal-actions">
        <button class="button button-secondary" type="button" @click="$emit('cancel')">
          取消
        </button>
        <button class="button button-danger" type="button" @click="$emit('confirm')">
          确认清理
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  open: boolean;
  title: string;
  description: string;
}>();

defineEmits<{
  cancel: [];
  confirm: [];
}>();
</script>
