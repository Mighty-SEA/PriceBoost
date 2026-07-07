<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content" :style="{ maxWidth: maxWidth }">
      <div class="modal-header">
        <h2 style="font-size: 18px; font-family: 'Outfit', sans-serif; color: var(--text-primary); margin: 0;">
          {{ title }}
        </h2>
        <button @click="$emit('close')" class="modal-close-btn">&times;</button>
      </div>
      <div class="modal-body">
        <slot></slot>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  title: {
    type: String,
    default: 'Detail Information'
  },
  maxWidth: {
    type: String,
    default: '800px'
  }
})
defineEmits(['close'])
</script>
