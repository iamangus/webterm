const BASE = window.location.origin + '/api/opencode'

function proxy(path, options = {}) {
  const url = BASE + '/proxy' + path
  const opts = {
    method: options.method || 'GET',
    headers: { 'Content-Type': 'application/json', ...options.headers },
  }
  if (options.body) opts.body = JSON.stringify(options.body)
  return fetch(url, opts).then(async (r) => {
    if (!r.ok) throw new Error(await r.text())
    const ct = r.headers.get('content-type') || ''
    if (ct.includes('json')) return r.json()
    return r.text()
  })
}

export const opencode = {
  status: () => fetch(BASE + '/status').then(r => r.json()),

  session: {
    list: () => proxy('/session?roots=true&limit=500'),
    create: (body) => proxy('/session', { method: 'POST', body }),
    get: (id) => proxy('/session/' + id),
    delete: (id) => proxy('/session/' + id, { method: 'DELETE' }),
    children: (id) => proxy('/session/' + id + '/children'),
    status: () => proxy('/session/status'),
    fork: (id, body) => proxy('/session/' + id + '/fork', { method: 'POST', body }),
    abort: (id) => proxy('/session/' + id + '/abort', { method: 'POST' }),
    diff: (id, query) => proxy('/session/' + id + '/diff' + (query ? '?' + query : '')),
  },

  message: {
    list: (sessionId, limit) => proxy('/session/' + sessionId + '/message' + (limit ? '?limit=' + limit : '')),
    send: (sessionId, body) => proxy('/session/' + sessionId + '/message', { method: 'POST', body }),
    sendAsync: (sessionId, body) => proxy('/session/' + sessionId + '/prompt_async', { method: 'POST', body }),
    get: (sessionId, msgId) => proxy('/session/' + sessionId + '/message/' + msgId),
  },

  project: {
    list: () => proxy('/project'),
    current: () => proxy('/project/current'),
  },

  config: {
    get: () => proxy('/config'),
  },

  provider: {
    list: () => proxy('/provider'),
  },

  agent: {
    list: () => proxy('/agent'),
  },

  file: {
    content: (path) => proxy('/file/content?path=' + encodeURIComponent(path)),
  },

  command: {
    list: () => proxy('/command'),
  },

  health: () => proxy('/global/health'),

  eventStream: () => new EventSource(BASE + '/proxy/event'),
}
