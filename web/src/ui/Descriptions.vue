<script setup lang="ts">
defineProps<{ column?: number }>()
</script>
<template>
  <dl class="desc">
    <template v-for="(row, i) in rows" :key="i">
      <div class="desc-row">
        <dt>{{ row[0] }}</dt>
        <dd><slot name="cell" :row="row" /></dd>
      </div>
    </template>
  </dl>
</template>
<script lang="ts">
export default { props: { rows: { type: Array as () => [string, any][], default: () => [] } } }
</script>
