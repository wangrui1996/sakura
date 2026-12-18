// 只使用题目索引，翻页和轮询均不改变播放顺序。内部单位为秒。
export function buildTracks(items, practice=false) {
  const tracks = []
  for (const item of items) {
    for (const media of item.audio_clips || []) {
      const start = (media.start_ms ?? 0) / 1000
      const end = media.end_ms == null ? null : media.end_ms / 1000
      let track = tracks.at(-1)
      const prev = track?.clips.at(-1)
      if (track?.asset === media.asset_id && prev.start === start && prev.end === end) {
        // 综合理解等共用同一段录音的连续小题只播放一次。
        if (!prev.ids.includes(item.id)) prev.ids.push(item.id)
        continue
      }
      if (practice || !track || track.asset !== media.asset_id || start < prev.start) {
        if (track && track.asset === media.asset_id) track.clipped = true
        track = { asset:media.asset_id, length:(media.duration_ms || 0)/1000, clips:[],
          clipped:practice || tracks.some(t => t.asset === media.asset_id) }
        if (track.clipped && !practice) for (const t of tracks) if (t.asset === track.asset) t.clipped = true
        tracks.push(track)
      }
      track.clips.push({ start, end, ids:[item.id] })
    }
  }
  return tracks
}

// 没有说明标签时，保留每道题的完整切片和短答题间隔。
// 同一次播放中仅对同一音轨连续向前的切片使用文件的完整前后段。
export function timeline(tracks, lengths, skip) {
  const parts = []
  let total = 0, known = true
  tracks.forEach((track, index) => {
    const duration = lengths[track.asset] || track.length
    if (!duration && !((skip || track.clipped) && track.clips.every(c => c.end != null))) known = false
    function add(start, end, ids) {
      if (end <= start) return
      parts.push({ index, start, end, ids, offset:total })
      total += end-start
    }
    let cursor = 0
    for (const [j, clip] of track.clips.entries()) {
      const end = Math.min(clip.end ?? (duration || Infinity), duration || Infinity)
      const start = Math.min(clip.start, duration || Infinity)
      if (start > cursor && ((!skip && !track.clipped) || (j && start-cursor <= 3))) {
        add(cursor, start, j && start-cursor <= 3 ? track.clips[j-1].ids : [])
      }
      const next = track.clips[j+1]
      const until = next && next.start > start ? Math.min(end,next.start) : end
      add(start,until,clip.ids)
      cursor = until
    }
    if (!skip && !track.clipped) add(cursor,duration || Infinity,[])
  })
  return { parts, total:known ? total : null }
}

export function locate(parts, index, time) {
  return parts.find(p => p.index > index || (p.index === index && time < p.end))
}
