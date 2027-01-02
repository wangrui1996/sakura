import { preloadCatalogs } from '../stores/learningCatalog.js'
import { papers, preferences, types } from '../stores/catalogEntries.js'

export function homeLayer(queue, page, level, personal) {
  page('learning')
  queue.add('catalogs', signal => preloadCatalogs(level, personal, signal), to => to.name === 'learning')
  page('papers')
  for (const kind of ['past', 'mock']) {
    queue.add('papers:'+kind, signal => papers(level, kind, signal),
      to => to.name === 'papers' && to.params.kind === kind)
  }
  page('training')
  const training = to => to.name === 'training'
  queue.add('types', signal => types(level, signal), training)
  if (personal) queue.add('preferences', signal => preferences(level, signal), training)
}

export function homePriority(path='') {
  if (path.startsWith('/papers/')) return ['page:papers','papers:'+path.split('/')[2]]
  if (path.startsWith('/training/')) return ['page:training','types','preferences']
  if (path.startsWith('/learning/')) return ['page:learning','catalogs']
  return []
}
