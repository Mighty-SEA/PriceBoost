<template>
  <div class="card">
    <div v-if="$slots.header || title" style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; flex-wrap: wrap; gap: 10px;">
      <h2 style="font-size: 16px; color: var(--text-primary); margin: 0; display: flex; align-items: center; gap: 8px;">
        <slot name="header-icon"></slot>
        <span>{{ title }}</span>
      </h2>
      <slot name="header-action"></slot>
    </div>
    <slot></slot>
  </div>
</template>

<script setup>
defineProps({
  title: {
    type: String,
    default: ''
  }
})
</script>
