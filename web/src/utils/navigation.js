import { practiceLink } from './practice.js'
import { skills, isExam } from './domain.js'

export const sections = [
  { label:'', entries:[{to:'/', icon:'home', name:'学习首页'}] },
  { label:'基础学习', entries:[
    {to:'/learning/vocabulary', icon:'book', name:'词汇学习', desc:'按教材单元学习单词、例句和关联词'},
    {to:'/learning/grammar', icon:'text', name:'语法学习', desc:'学习接续、说明和例句，完成单元练习'},
  ]},
  { label:'训练与复习', entries:[
    {to:'/training/specialized', icon:'target', name:'专项训练', desc:'按题型练习词汇、语法、阅读和听力'},
    {to:'/review/mistakes', icon:'retry', name:'错题本', desc:'重练尚未掌握的题目'},
  ]},
  { label:'考试中心', entries:[
    {to:'/papers/past', icon:'paper', name:'历年真题', desc:'按年份筛选已发布的真题'},
    {to:'/papers/mock', icon:'clock', name:'模拟考试', desc:'按阶段作答，交卷后统一批改'},
  ]},
  { label:'个人中心', entries:[
    {to:'/review/favorites', icon:'star', name:'我的收藏', desc:'复习收藏的词汇、语法和试题'},
    {to:'/history', icon:'history', name:'学习记录'},
    {to:'/statistics', icon:'chart', name:'学习统计'},
  ]},
]
export const homeCards = sections.flatMap(s=>s.entries).filter(e=>e.desc)
export const trainingLinks = Object.entries(skills).map(([skill,name])=>({
  skill, name, to:{path:'/training/specialized',query:{skill}},
}))
export function activePath(route) {
  if (route.name === 'personal-training') return '/review/'+route.params.mode
  if (route.params.skill) return '/learning/'+route.params.skill
  return route.path
}
export function attemptPath(row) {
  if(row.status==='active' && row.practice_filter?.scope){
    const target=practiceLink(row)
    return {path:target.path,query:{...target.query,round:row.id,level:row.level}}
  }
  if (row.status==='active' && isExam(row.mode)) return {path:'/attempts/'+row.id,state:{continueExam:row.id}}
  return '/attempts/'+row.id+(row.status==='submitted'?'/result':'')
}
