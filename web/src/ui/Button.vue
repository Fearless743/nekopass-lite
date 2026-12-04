<script setup lang="ts">
const props = defineProps<{
  variant?: 'primary' | 'secondary' | 'danger' | 'ghost' | 'link'
  size?: 'sm'
  loading?: boolean
  disabled?: boolean
  type?: 'button' | 'submit' | 'reset'
}>()
</script>
<template>
  <button
    class="btn"
    :class="[`btn--${variant || 'secondary'}`, size === 'sm' && 'btn--sm', loading && 'is-loading']"
    :disabled="disabled || loading"
    :type="type || 'button'"
    :aria-busy="loading || undefined"
  >
    <span v-if="loading" class="btn-spinner" aria-hidden="true" />
    <slot />
  </button>
</template>
