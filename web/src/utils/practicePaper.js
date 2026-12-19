import {paperNumbers} from './examPaper.js'

const directions={
  vocab_reading:'＿＿＿の言葉の読み方として最もよいものを',
  vocab_spelling:'＿＿＿の言葉を漢字で書くとき、最もよいものを',
  vocab_formation:'（　　　）に入れるのに最もよいものを',
  vocab_context:'（　　　）に入れるのに最もよいものを',
  vocab_paraphrase:'＿＿＿の言葉に意味が最も近いものを',
  vocab_usage:'次の言葉の使い方として最もよいものを',
  grammar_form:'次の文の（　　　）に入れるのに最もよいものを',
  grammar_order:'次の文の　★　に入る最もよいものを',
  grammar_text:'次の文章を読んで、文章全体の内容を考えて、空欄に入る最もよいものを',
  reading_integrated:'次のＡとＢの文章を読んで、後の問いに対する答えとして最もよいものを',
  reading_info:'次の資料を見て、後の問いに対する答えとして最もよいものを',
  listening_task:'まず質問を聞いてください。それから話を聞いて、最もよいものを',
  listening_point:'まず質問を聞いてください。選択肢を読んでから話を聞いて、最もよいものを',
  listening_summary:'話を聞いて、質問に対する答えとして最もよいものを',
  listening_utterance:'絵を見ながら質問を聞いて、最もよいものを',
  listening_quick_response:'文を聞いて、それに対する返事として最もよいものを',
  listening_integrated:'話を聞いて、質問に対する答えとして最もよいものを',
}
function instructions(row){
  const lead=directions[row.type_code] || (row.skill==='reading'
    ? '次の文章を読んで、後の問いに対する答えとして最もよいものを'
    : '次の問いに対する答えとして最もよいものを')
  const choices=row.options.map((_,i)=>String(i+1).replace(/\d/g,d=>String.fromCharCode(65296+Number(d)))).join('・')
  return lead+'、'+choices+'から一つ選びなさい。'
}

// 只构造显示索引，原始题目仍负责保存作答。分批追加时不改变此前的题号。
export function practicePaper(items,types=[],unit=false){
  const skills=new Map(types.map(t=>[t.code,t.skill]))
  const rows=[]
  let group=0, materialStart=0
  for(const [i,item] of items.entries()){
    const prev=rows.at(-1)
    const skill=item.skill || skills.get(item.type_code)
    const shared=!!item.material_id && item.material_id===prev?.material_id && item.type_code===prev.type_code
    const start=!prev || (unit && (prev.originalGroup!==item.group_id || prev.presentation?.section!==item.presentation?.section)) || item.type_code!==prev.type_code || item.options.length!==prev.options.length ||
      (!shared && (skill==='reading' || item.type_code==='grammar_text'))
    if(start)group++
    if(!shared)materialStart=i
    const row={...item,skill,originalGroup:item.group_id,group_id:group,position:i+1,section_no:i+1,shared,materialStart,startsGroup:start,
      audio_clips:(item.material?.media || []).filter(m=>m.role==='audio')}
    if(start)row.instructions=(unit && item.instructions) || instructions(row)
    rows.push(row)
  }
  const numbers=paperNumbers(rows)
  // 篇章文法原文中的空格编号不能被随机练习的流水号覆盖。
  for(const row of rows){
    if(unit){
      const label=numbers.byId.get(row.id)
      const part=row.presentation?.section
      if(part)label.title=part.replace('基础','基礎').replace('实战','実戦')
      const n=String(row.presentation?.source_no || row.item_no || row.position)
      Object.assign(label,{number:n,text:n,label:label.title+' · '+n})
    }
    if(row.type_code!=='grammar_text')continue
    const n=row.prompt?.match(/^【(\d+)】に入る/)?.[1]
    if(n){
      const label=numbers.byId.get(row.id)
      Object.assign(label,{number:n,text:n,label:label.title+" · "+n})
    }
  }
  return {rows,numbers}
}
