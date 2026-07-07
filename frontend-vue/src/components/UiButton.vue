<template>
  <button 
    class="btn" 
    :class="variantClass" 
    :type="type" 
    :disabled="disabled || loading"
  >
    <div v-if="loading" class="spinner" style="width: 14px; height: 14px;"></div>
    <slot v-else></slot>
  </button>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  variant: {
    type: String,
    default: 'primary'
  },
  type: {
    type: String,
    default: 'button'
  },
  disabled: {
    type: Boolean,
    default: false
  },
  loading: {
    type: Boolean,
    default: false
  }
})

const variantClass = computed(() => {
  return {
    'btn-primary': props.variant === 'primary',
    'btn-secondary': props.variant === 'secondary',
    'btn-danger': props.variant === 'danger'
  }
})
</script>
