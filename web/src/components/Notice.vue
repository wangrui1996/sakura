<script setup>
import { useNotice } from '../stores/notice.js'
import NoticeBanner from './NoticeBanner.vue'
const { current, failure, dismiss } = useNotice()
</script>
<template>
  <Transition name="dismiss">
    <div v-if="current" class="notice-slot">
      <div>
        <NoticeBanner :key="current.id" :notice="current" @close="dismiss" />
        <small v-if="failure" role="status" class="error">{{ failure }}</small>
      </div>
    </div>
  </Transition>
</template>
<style scoped>
.notice-slot {
  display: grid;
  grid-template-rows: 1fr;
  min-width: 0;
  margin-bottom: -4px;
  --gap: 20px;
}
.notice-slot > div {
  overflow: hidden;
  min-height: 0;
  min-width: 0;
}
@media (max-width: 700px) {
  .notice-slot {
    --gap: 15px;
    margin-bottom: -3px;
  }
}
@media (prefers-reduced-motion: no-preference) {
  .dismiss-leave-active {
    transition:
      grid-template-rows 0.18s ease,
      opacity 0.15s,
      margin-bottom 0.18s;
    pointer-events: none;
  }
  .dismiss-leave-to {
    grid-template-rows: 0fr;
    opacity: 0;
    margin-bottom: calc(-1 * var(--gap));
  }
}
</style>
