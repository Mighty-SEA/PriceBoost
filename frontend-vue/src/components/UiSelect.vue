<template>
  <div class="form-group" style="margin-bottom: 0; min-width: 140px;">
    <label v-if="label" class="form-label" :for="id">{{ label }}</label>
    <select
      :id="id"
      class="input-control select-control"
      :value="modelValue"
      @change="$emit('update:modelValue', $event.target.value)"
    >
      <slot></slot>
    </select>
  </div>
</template>

<script setup>
defineProps({
  modelValue: {
    type: [String, Number],
    default: ''
  },
  label: {
    type: String,
    default: ''
  },
  id: {
    type: String,
    required: true
  }
})
defineEmits(['update:modelValue'])
</script>

<style scoped>
select.select-control {
  background-image: url("data:image/svg+xml;charset=UTF-8,%3csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='%2371717a' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3e%3cpolyline points='6 9 12 15 18 9'%3e%3c/polyline%3e%3c/svg%3e");
  background-repeat: no-repeat;
  background-position: right 12px center;
  background-size: 16px;
  padding-right: 32px;
  appearance: none;
  cursor: pointer;
}
</style>
