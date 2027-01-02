<script setup>
import { dateText } from '../utils/domain.js'
import { isNumberTitle } from '../utils/examPaper.js'
import JapaneseText from './JapaneseText.vue'
import ReviewExplanation from './ReviewExplanation.vue'
import LoadMore from './LoadMore.vue'

defineProps({ list: Object, mistakes: Boolean, training: Function })
defineEmits(['remove'])
</script>
<template>
  <section v-if="list.total">
    <h2>{{mistakes?'待复习试题':'收藏试题'}} · {{list.total}}</h2>
    <div class="panel">
      <div v-for="row in list.items" :key="row.question_id" v-show="!row.removing" class="list-row review-row">
        <div>
          <span class="pill">{{row.type_name || row.type_code}}</span>
          <small>{{[row.source_title,row.material_title,row.item_no && '第 '+row.item_no+' 题'].filter(Boolean).join(' · ')}}</small>
          <p><JapaneseText v-if="row.prompt && !isNumberTitle(row.prompt)" :item="row" standalone />
            <span v-else>{{row.material_title||'材料题'}}</span></p>
          <small>{{mistakes?`答错 ${row.wrong_count} 次 · ${dateText(row.last_wrong_at)}`:dateText(row.created_at)}}</small>
        </div>
        <RouterLink class="primary button" :to="training(row.question_id)">单题练习</RouterLink>
        <button class="secondary" :disabled="row.removing" @click="$emit('remove',row)">{{mistakes?'标记已掌握':'取消收藏'}}</button>
        <ReviewExplanation v-if="mistakes" :id="row.question_id"/>
      </div>
    </div>
  </section>
  <LoadMore :list="list" :auto="mistakes"/>
</template>
<style scoped>
.review-row{flex-wrap:wrap}
.review-row>div{flex:1 1 260px;min-width:0;overflow-wrap:anywhere}
.review-row p{font-size:18px;margin:8px 0}
.review-row small{color:var(--muted)}
@media(max-width:540px){
  .review-row>div:first-child{flex-basis:100%}
  .review-row>.button,.review-row>button{flex:1 1 auto;min-height:44px}
}
</style>
