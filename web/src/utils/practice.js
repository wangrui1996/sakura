import { skills } from './domain.js'

export const scopes = {smart:'智能练习',all:'全部题目',new:'未做题目',wrong:'答错题目',exclude_correct:'排除已答对',favorites:'收藏题目'}
export const orders = {random:'随机顺序',sequence:'顺序练习',errors:'错题优先'}
export function practiceSettings(input={},personal=false,mode='specialized'){
  const skill=Object.hasOwn(skills,input.skill)?input.skill:mode==='specialized'?'vocabulary':''
  const order=Object.hasOwn(orders,input.order) && (personal || input.order!=='errors')?input.order:'random'
  const scope=mode==='mistakes'?'pending':mode==='favorites'?'favorites':
    !personal?'all':Object.hasOwn(scopes,input.scope)?input.scope:'smart'
  return {skill,type_code:typeof input.type_code==='string'?input.type_code:'',order,scope}
}
export function practiceLink(row){
  const f=row.practice_filter
  return {path:'/training/'+row.mode,query:{...f,skill:f.skill||undefined}}
}
export function practiceSummary(f,names={}){
  return [skills[f.skill],names[f.type_code],scopes[f.scope] || '错题本',orders[f.order]].filter(Boolean).join(' · ')
}
export function answerGroups(items, unit) {
  const groups = []
  for (const item of items) {
    const key = unit ? JSON.stringify([item.section_id, item.group_id ?? item.group, item.instructions]) : ''
    if (groups.at(-1)?.key !== key) groups.push({ key, label: unit ? item.group : '', items: [] })
    groups.at(-1).items.push(item)
  }
  return groups
}
