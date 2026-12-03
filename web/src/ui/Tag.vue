<script setup lang="ts">
withDefaults(defineProps<{ type?: 'accent' }>(), { type: undefined })
</script>
<template>
  <span class="tag" :class="type ? `tag--${type}` : undefined"><slot /></span>
</template>
