<script setup>
defineProps({ loading: Boolean, error: String, empty: Boolean, emptyText: { type: String, default: '暂无数据' } })
defineEmits(['retry'])
</script>
<template><div v-if="loading" class="panel state" role="status">加载中…</div><div v-else-if="error" class="panel state" role="alert"><p class="error-text">{{error}}</p><button class="secondary" @click="$emit('retry')">重试</button></div><div v-else-if="empty" class="panel state">{{emptyText}}</div><slot v-else /></template>
