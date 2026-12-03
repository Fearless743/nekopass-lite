<script setup lang="ts">
const props = defineProps<{
  variant?: 'primary' | 'secondary' | 'danger' | 'ghost' | 'link'
  size?: 'sm'
  loading?: boolean
  disabled?: boolean
  type?: string
}>()
</script>
<template>
  <button
    class="btn"
    :class="[`btn--${variant || 'secondary'}`, size === 'sm' && 'btn--sm']"
    :disabled="disabled || loading"
    :type="type || 'button'"
  >
    <slot />
  </button>
</template>
