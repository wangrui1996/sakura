<script setup>
import NavIcon from './NavIcon.vue'
defineProps({loading:Boolean,error:String,empty:Boolean,emptyText:{type:String,default:'暂无数据'}})
defineEmits(['retry'])
</script>
<template>
  <slot v-if="loading" name="loading"><div class="panel loading" role="status" aria-label="加载中"><i v-for="i in 3" :key="i"/></div></slot>
  <div v-else-if="error" class="panel state" role="alert"><p class="error-text">{{error}}</p><button class="secondary" @click="$emit('retry')">重试</button></div>
  <div v-else-if="empty" class="panel state"><NavIcon name="book"/><slot name="empty">{{emptyText}}</slot></div>
  <slot v-else/>
</template>
<style scoped>
.state{display:grid;justify-items:center;gap:10px}
.loading i{display:block;background:#edf1ec;height:16px;margin:14px 0;border-radius:6px}
.loading i:first-child{width:35%}.loading i:last-child{width:70%}
</style>
