import { observeOperations } from '../api/changes.js'
import { clearEntryData,updatePaperCount } from './catalogEntries.js'
import { invalidateDashboard } from './dashboard.js'
import { invalidatePractice } from './learningCatalog.js'
import { publishChange } from './mutations.js'

// The same invalidations are used for normal completion and recovered writes.
export function installOperationEffects(level) {
  function papers(event){
    const kind={past_exam:'past',mock_exam:'mock'}[event.mode]
    if (kind) clearEntryData('papers:'+(event.level || level())+':'+kind)
    if (event.mode==='unit_practice') invalidatePractice(event.unit_skill ? event.level : undefined,event.unit_skill)
  }
  function graded(){
    publishChange({kind:'mistake'})
    invalidateDashboard(['summary','mistakes','history','abilities'])
  }
  const handlers={
    'membership.changed':()=>publishChange({kind:'membership'}),
    'mistake.changed':()=>{
      publishChange({kind:'mistake'})
      invalidateDashboard(['mistakes'])
    },
    'practice.started':()=>{
      clearEntryData('preferences:')
      invalidateDashboard(['history'])
    },
    'attempt.started':event=>{ papers(event); invalidateDashboard(['history']) },
    'attempt.changed':()=>invalidateDashboard(['history']),
    'attempt.completed':event=>{ papers(event); graded() },
    'answer.saved':event=>{
      if (event.graded) return graded()
      updatePaperCount(event.id,event.delta)
      invalidateDashboard(['history'])
    }
  }
  return observeOperations(event=>handlers[event.kind]?.(event))
}
