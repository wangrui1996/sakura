<script setup>
import PageState from './PageState.vue'
defineProps({ resource: { type: Object, required: true } })
</script>

<template>
  <PageState :loading="resource.loading" :error="resource.error" @retry="resource.retry">
    <template #loading>
      <div class="panel placeholder" role="status" :aria-label="resource.label+'加载中'">
        <span>{{ resource.label }}</span><i/><i/>
      </div>
    </template>
    <slot :data="resource.data"/>
  </PageState>
</template>

<style scoped>
.placeholder{display:grid;gap:12px;color:var(--muted);align-content:center;min-height:130px}
i{height:12px;border-radius:5px;background:#edf1ec;width:85%}
i:last-child{width:52%}
</style>
