import { modes,skills,percent } from './domain.js'
import { practiceSummary } from './practice.js'
export function recordTitle(r,names={}){
  return [r.level,modes[r.mode],(r.practice_filter?.wrong_from?'错题重练 · '+r.title:r.title) || (r.practice_filter && practiceSummary(r.practice_filter,names))].filter(Boolean).join(' · ')
}
export function abilities(rows){
  return Object.entries(skills).map(([skill,name])=>{
    const group=rows.filter(r=>r.mode && r.skill===skill)
    const sum=k=>group.reduce((n,r)=>n+Number(r[k]),0)
    const correct=sum('correct'),total=sum('total')
    return {skill,name,correct,total,accuracy:percent(correct,total)}
  })
}
export function groupHistory(rows,now=new Date()){
  const midnight=new Date(now).setHours(0,0,0,0)
  const since=n=>{const d=new Date(midnight);return d.setDate(d.getDate()-n)}
  const groups={'进行中':[],'今天':[],'昨天':[],'近七天':[],'更早':[]}
  for(const r of rows){
    const t=Date.parse(r.started_at)
    groups[r.status==='active'?'进行中':t>=midnight?'今天':t>=since(1)?'昨天':t>=since(6)?'近七天':'更早'].push(r)
  }
  return Object.entries(groups).filter(([,list])=>list.length)
}
