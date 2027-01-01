// Messages carry change notifications only. No exam answers or session credentials.
export function crossTab(topic, receive, win = window) {
  const key = 'sakura.events.' + topic
  let channel
  try { channel = new win.BroadcastChannel(key) } catch {}
  function storage(event) {
    if (event.key !== key || !event.newValue) return
    try { receive(JSON.parse(event.newValue).message) } catch {}
  }
  if (channel) channel.onmessage = event => receive(event.data)
  else win.addEventListener('storage',storage)
  return {
    post(message) {
      try {
        if (channel) channel.postMessage(message)
        else {
          win.localStorage.setItem(key,JSON.stringify({message,nonce:Math.random()}))
          win.localStorage.removeItem(key)
        }
      } catch {}
    },
    close() {
      channel?.close()
      win.removeEventListener('storage',storage)
    }
  }
}
