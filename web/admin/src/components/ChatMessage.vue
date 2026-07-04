<template>
  <div :class="['message', role]">
    <div class="bubble">{{ content }}</div>
  </div>
</template>

<script setup lang="ts">
defineProps<{ role: string; content: string }>()
</script>

<style scoped>
.message { margin: 8px 0; display: flex; }
.message.user { justify-content: flex-end; }
.bubble { padding: 10px 14px; border-radius: 8px; background: #f0f0f0; max-width: 70%; }
.message.user .bubble { background: #409eff; color: white; }
</style>
