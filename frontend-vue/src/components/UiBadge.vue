<template>
  <span class="badge" :class="badgeClass">
    <slot></slot>
  </span>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  type: {
    type: String,
    default: 'new'
  }
})

const badgeClass = computed(() => {
  const t = props.type ? props.type.toLowerCase() : ''
  return {
    'badge-cheap': t === 'cheap',
    'badge-fair': t === 'fair',
    'badge-expensive': t === 'expensive',
    'badge-new': t === 'new' || t === 'baru',
    'badge-used': t === 'used' || t === 'bekas'
  }
})
</script>
