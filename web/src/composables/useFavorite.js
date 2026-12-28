import {api} from '../api/client.js'

// Only keep successful local edits for this attempt, so a pending page cannot undo a click.
export function useFavorite(){
  const edits=new Map()
  function reconcile(rows){
    for(const row of rows){
      if(edits.has(row.question_id))row.favorite=edits.get(row.question_id)
    }
  }
  async function toggle(row){
    if(!row || row.favBusy)return
    const value=!row.favorite
    row.favBusy=true
    row.error=''
    try{
      await api.favorite(row.question_id,value)
      edits.set(row.question_id,value)
      row.favorite=value
      return value
    }catch(e){row.error=e.message}
    finally{row.favBusy=false}
  }
  return {toggle,reconcile}
}
