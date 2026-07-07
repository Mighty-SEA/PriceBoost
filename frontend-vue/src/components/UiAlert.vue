<template>
  <div class="alert-box" :class="type">
    <slot></slot>
  </div>
</template>

<script setup>
defineProps({
  type: {
    type: String,
    default: 'error' // 'success', 'error'
  }
})
</script>
