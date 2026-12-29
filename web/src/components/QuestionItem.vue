<script setup>
import { chooseNumber } from '../utils/domain.js'
import { paperMaterial, optionLayout } from '../utils/examPaper.js'
import JapaneseText from './JapaneseText.vue'
import MaterialContent from './MaterialContent.vue'
defineProps({
  item:Object, number:Object, selected:Number, disabled:Boolean, stream:Boolean, takingExam:Boolean,
  personal:Boolean, favorite:Boolean, favBusy:Boolean, materialVisible:{type:Boolean,default:true},
})
defineEmits(['choose','favorite'])
</script>
<template>
  <MaterialContent v-if="item.material && materialVisible" :material="paperMaterial(item.material,stream)"
    :exam="stream" :taking-exam="takingExam" :reading="item.skill === 'reading' || item.type_code?.startsWith('reading_')" />
  <div class="question-top">
    <strong lang="ja" class="paper-no" :class="{boxed:!number.listening}">{{ number.text }}</strong>
    <JapaneseText class="question-prompt" :item="item" :standalone="!stream && !item.group_id" />
    <slot />
    <button v-if="personal" class="star" :disabled="favBusy" @click="$emit('favorite')"
      :aria-pressed="favorite" :aria-label="favorite?'取消收藏':'收藏'">
      {{favorite?'★':'☆'}}
    </button>
  </div>
  <div class="options" :class="optionLayout(item.options || [])" role="group" :aria-label="number.label">
    <button v-for="(opt,k) in item.options" :key="opt.id" class="option"
      :class="{soundOnly:!opt.content, selected:selected===opt.id, correct:item.result && opt.id===item.correct_option_id, wrong:item.result==='wrong' && opt.id===item.selected_option_id}" :aria-pressed="selected===opt.id"
      :disabled="disabled"
      @click="$emit('choose',opt.id)">
      <span class="option-number">{{chooseNumber(item,opt,k)}}</span>
      <span v-if="opt.content" lang="ja">{{opt.content}}</span>
      <span v-if="item.result && opt.id===item.correct_option_id" aria-label="正确答案">✓</span>
      <span v-else-if="item.result==='wrong' && opt.id===item.selected_option_id" aria-label="误选">×</span>
    </button>
  </div>
</template>
<style scoped>
.question-top{flex-wrap:wrap;justify-content:flex-start;align-items:baseline;gap:10px}

.question-prompt{flex:1 1 14rem;min-width:0;margin:0}
.paper-no{font-size:18px;font-variant-numeric:tabular-nums;white-space:nowrap}
.boxed{border:1.5px solid currentColor;min-width:1.8em;text-align:center;padding:0 5px;line-height:1.6}
.listening .paper-no{color:#4e52bb}
@media(max-width:600px){.question-prompt{order:1;flex-basis:100%}}
.question-prompt,.option{font-family:var(--mincho)}

.star{color:#717b75;background:none;border:0;font-size:22px;padding:4px 8px;margin-left:auto;min-width:38px;min-height:38px}
.star[aria-pressed=true]{color:#a56a08}
.options{gap:4px 8px;grid-template-columns:minmax(0,1fr);padding-left:40px}
.options.four{grid-template-columns:repeat(4,minmax(0,1fr))}
.options.three{grid-template-columns:repeat(3,minmax(0,1fr))}
.options.two{grid-template-columns:repeat(2,minmax(0,1fr))}
.option{display:flex;align-items:center;min-width:0;padding:8px;gap:10px;border:1px solid transparent;border-radius:6px;font-size:17px;line-height:1.65;overflow-wrap:anywhere}
.option-number{background:transparent;border:none;min-width:1.65em;height:1.65em;font-family:Arial,sans-serif;font-size:16px}
.option:not(:disabled):hover{background:#f4f7f4}
.option.selected,.option.selected:hover{background:#e6f3eb;border-color:#77a38c;color:#174b35}
.option.selected .option-number{background:#286344;color:white;border-radius:50%;min-width:1.65em}
.option.soundOnly{justify-content:center;border-color:#cfd7d2}
@media(max-width:900px){.options.four{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:680px){

 .options{padding-left:0}
 .options.two{grid-template-columns:minmax(0,1fr)}

 .option{font-size:16px;padding:7px 4px;gap:5px}
.question-prompt{font-size:17px}
}

.option.correct,.option.correct.selected{background:#e6f3eb;border-color:#77a38c;color:#174b35}
.option.wrong.selected{background:#fcecee;border-color:#da9ba0;color:#922935}
.option.wrong.selected .option-number{background:#af3640;color:white}

@container practice (max-width:620px){.options.four{grid-template-columns:repeat(2,minmax(0,1fr))}}
@container practice (max-width:760px){.options.two{grid-template-columns:1fr}.options{padding-left:0}}
</style>
