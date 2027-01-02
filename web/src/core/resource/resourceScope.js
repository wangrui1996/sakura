// Session resources survive level changes. Level resources never cross a login.
export function createScope(){
  const entries=new Map()
  return {
    get(key,create){
      if(!entries.has(key)) entries.set(key,create())
      return entries.get(key)
    },
    each(prefix,fn){
      for(const [key,value] of entries) if(key.startsWith(prefix)) fn(value,key)
    },
    clear(prefix=''){
      this.each(prefix,(entry,key)=>{entries.delete(key);entry.dispose()})
    }
  }
}
