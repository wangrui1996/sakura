<script setup>
import { ref,watch } from 'vue'
const props=defineProps({hidden:Boolean,label:String,reset:String})
const revealed=ref(false)
watch(()=>[props.hidden,props.reset],()=>{revealed.value=false})
</script>
<template>
  <slot v-if="!hidden"/>
  <button v-else class="reveal" :aria-expanded="revealed" @click="revealed=!revealed">
    <slot v-if="revealed"/><span v-else>查看{{label}}</span>
  </button>
</template>
<style scoped>
.reveal{font:inherit;text-align:left;white-space:normal;padding:2px 6px;background:#f1f5ef;color:var(--green);overflow-wrap:anywhere}
.reveal span{font:13px var(--ui-font)}
</style>
