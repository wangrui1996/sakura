<script setup>
import { itemPath } from '../utils/learning.js'
defineProps({ rows: { type: Array, required: true }, skill: { type: String, required: true }, personal: Boolean, busy: { default: null }, showUnit: Boolean })
defineEmits(['toggle'])
</script>
<template>
  <div class="panel learning-list">
    <div v-for="row in rows" :key="row.id" class="learning-row">
      <RouterLink class="learning-row-main" :to="itemPath(skill,row.id)">
        <span class="learning-number mono">{{row.source_no}}</span>
        <div class="learning-row-text">
          <small v-if="showUnit">{{row.unit_title}}</small>
          <strong lang="ja">{{row.word || row.pattern}}</strong>
          <small v-if="row.reading || row.accent || row.part_of_speech" lang="ja">{{[row.reading,row.accent,row.part_of_speech].filter(Boolean).join(' · ')}}</small>
          <span class="learning-meaning">{{row.meaning}}</span>
        </div>
      </RouterLink>
      <div v-if="personal" class="learning-actions">
        <button class="secondary" :class="{ 'learning-selected': row.is_learned }" :aria-pressed="!!row.is_learned" :disabled="busy!==null" @click="$emit('toggle',row,'is_learned')">{{row.is_learned?'✓ 已学习':'标记学习'}}</button>
        <button class="secondary" :class="{ 'learning-selected': row.is_favorite }" :aria-pressed="!!row.is_favorite" :disabled="busy!==null" @click="$emit('toggle',row,'is_favorite')">{{row.is_favorite?'★ 已收藏':'☆ 收藏'}}</button>
      </div>
    </div>
  </div>
</template>
