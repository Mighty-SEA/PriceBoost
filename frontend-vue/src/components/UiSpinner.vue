<template>
  <div style="display: flex; flex-direction: column; align-items: center; justify-content: center; padding: 40px; gap: 15px; width: 100%;">
    <div class="spinner" :style="{ width: size, height: size }"></div>
    <p v-if="label" style="color: var(--text-secondary); font-size: 13px; margin: 0;">{{ label }}</p>
  </div>
</template>

<script setup>
defineProps({
  size: {
    type: String,
    default: '32px'
  },
  label: {
    type: String,
    default: ''
  }
})
</script>
