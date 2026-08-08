<script>
  import { onMount, tick } from 'svelte'
  import { opencode } from '../lib/opencode-api.js'
  import { store } from '../lib/stores.svelte.js'
  import { api } from '../lib/api.js'
  import OpenCodeMessage from './OpenCodeMessage.svelte'
  import Icon from './Icon.svelte'

  let inputText = $state('')
  let sending = $state(false)
  let loading = $state(false)
  let messagesEl
  let files = $state([])
  let commands = $state([])

  async function loadMessages() {
    if (!store.ocActiveSession) return
    loading = true
    try {
      const data = await opencode.message.list(store.ocActiveSession.id, 50)
      const flat = []
      if (Array.isArray(data)) {
        data.forEach(entry => {
          const info = entry.info || {}
          const role = info.role
          const meta = {
            id: info.id,
            role,
            modelID: info.modelID,
            providerID: info.providerID,
            agent: info.agent,
            time: info.time,
            cwd: info.path?.cwd
          }
          if (Array.isArray(entry.parts)) {
            entry.parts.forEach(p => {
              flat.push({ ...p, role, _meta: meta, _msgId: info.id })
            })
          }
        })
      }
      store.ocMessages = flat
    } catch (err) {
      store.ocError = 'Failed to load messages: ' + err.message
    }
    loading = false
    scrollToBottom()
  }

  function buildSendBody(parts) {
    const body = { parts }
    if (store.ocSelectedProvider && store.ocSelectedModel) {
      body.model = {
        providerID: store.ocSelectedProvider,
        modelID: store.ocSelectedModel
      }
    }
    if (store.ocSelectedAgent) {
      body.agent = store.ocSelectedAgent
    }
    return body
  }

  async function sendMessage() {
    const text = inputText.trim()
    if (!text || !store.ocActiveSession || sending) return
    closePopover()

    function prtId() { return 'prt-' + crypto.randomUUID() }
    const meta = {
      id: crypto.randomUUID(),
      role: 'user',
      time: { created: Date.now() }
    }
    const userPart = {
      id: prtId(),
      sessionID: store.ocActiveSession.id,
      messageID: meta.id,
      type: 'text',
      text,
      role: 'user',
      _meta: meta,
      _msgId: meta.id
    }
    store.ocMessages = [...store.ocMessages, userPart]
    inputText = ''

    if (isShellMode(text)) {
      sending = true
      const cmd = text.replace(/^!\s*/, '')
      const shellPart = {
        id: prtId(),
        sessionID: store.ocActiveSession.id,
        messageID: crypto.randomUUID(),
        type: 'tool',
        tool: 'bash',
        state: { status: 'running', startTime: Date.now(), input: { command: cmd } },
        role: 'assistant',
        _meta: null,
        _msgId: null
      }
      store.ocMessages = [...store.ocMessages, shellPart]
      try {
        const out = await api.post('/terminal/exec', { command: cmd })
        shellPart.state = {
          status: out.exitCode === 0 ? 'completed' : 'error',
          startTime: shellPart.state.startTime,
          endTime: Date.now(),
          output: out.output || '',
          error: out.exitCode !== 0 ? (out.stderr || '') : ''
        }
      } catch (err) {
        shellPart.state.status = 'error'
        shellPart.state.error = err.message
        shellPart.state.endTime = Date.now()
      }
      store.ocMessages = [...store.ocMessages]
      sending = false
      scrollToBottom()
      return
    }

    sending = true
    try {
      await opencode.message.sendAsync(store.ocActiveSession.id, buildSendBody([userPart]))
      setTimeout(async () => {
        await loadMessages()
        sending = false
      }, 800)
    } catch (err) {
      store.ocError = 'Failed to send: ' + err.message
      sending = false
    }
  }

  async function abort() {
    if (!store.ocActiveSession) return
    try {
      await opencode.session.abort(store.ocActiveSession.id)
    } catch {}
    sending = false
    setTimeout(loadMessages, 300)
  }

  function scrollToBottom() {
    tick().then(() => {
      if (messagesEl) messagesEl.scrollTop = messagesEl.scrollHeight
    })
  }

  function handleKeydown(e) {
    if (popover.open) {
      if (e.key === 'ArrowDown') {
        e.preventDefault()
        popover.cursor = Math.min(popover.cursor + 1, popover.items.length - 1)
      } else if (e.key === 'ArrowUp') {
        e.preventDefault()
        popover.cursor = Math.max(popover.cursor - 1, 0)
      } else if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault()
        acceptPopover()
      } else if (e.key === 'Escape') {
        e.preventDefault()
        closePopover()
      } else {
        setTimeout(updatePopover, 0)
      }
      return
    }
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      sendMessage()
    } else {
      setTimeout(updatePopover, 0)
    }
  }

  function isShellMode(text) {
    return text.trimStart().startsWith('!')
  }

  let popover = $state({ open: false, mode: '', query: '', items: [], cursor: 0, start: 0 })

  function closePopover() {
    popover = { open: false, mode: '', query: '', items: [], cursor: 0, start: 0 }
  }

  function updatePopover() {
    if (!inputText) {
      if (popover.open) closePopover()
      return
    }
    const text = inputText
    const cursor = text.length
    let i = cursor - 1
    let mode = ''
    let start = 0
    if (text[i] === '@') { mode = 'mention'; start = i }
    else if (text[i] === '/') { mode = 'command'; start = i }
    else if (text[i] === '#') { mode = 'snippet'; start = i }
    else {
      while (i >= 0 && /[\w./\-_]/.test(text[i])) i--
      if (i >= 0 && (text[i] === '@' || text[i] === '/' || text[i] === '#')) {
        mode = text[i] === '@' ? 'mention' : text[i] === '/' ? 'command' : 'snippet'
        start = i
      }
    }
    if (!mode) { if (popover.open) closePopover(); return }
    const query = text.slice(start + 1).toLowerCase()
    let items = []
    if (mode === 'mention') {
      const agents = store.ocAgentList
        .filter(a => a.name.toLowerCase().includes(query))
        .slice(0, 6)
        .map(a => ({ kind: 'agent', label: a.name, value: '@' + a.name, desc: a.description || '' }))
      const fileMatches = files
        .filter(f => f.path.toLowerCase().includes(query))
        .slice(0, 8)
        .map(f => ({ kind: 'file', label: f.path.split('/').pop(), value: '@' + f.path, desc: f.path }))
      items = [...agents, ...fileMatches]
    } else if (mode === 'command') {
      items = commands
        .filter(c => c.name.toLowerCase().includes(query) || (c.description || '').toLowerCase().includes(query))
        .slice(0, 8)
        .map(c => ({ kind: 'command', label: '/' + c.name, value: '/' + c.name, desc: c.description || '' }))
    } else if (mode === 'snippet') {
      const snippets = (store.ocSnippets || []).filter(s => s.label.toLowerCase().includes(query))
      items = snippets.slice(0, 8).map(s => ({
        kind: 'snippet',
        label: s.label,
        value: '#' + s.label,
        desc: s.content.slice(0, 40)
      }))
    }
    if (items.length === 0) { if (popover.open) closePopover(); return }
    popover = { open: true, mode, query, items, cursor: 0, start }
  }

  function acceptPopover() {
    if (!popover.open) return
    const item = popover.items[popover.cursor]
    if (!item) return
    const before = inputText.slice(0, popover.start)
    const after = ' '
    if (item.kind === 'file') {
      const path = item.value.slice(1)
      inputText = before + '@' + path + after + inputText.slice(popover.start + 1 + popover.query.length).replace(/^@?/, '')
    } else {
      inputText = before + item.value + after
    }
    closePopover()
  }

  function onInputChange() {
    updatePopover()
  }

  function modelOptionsFor(providerID) {
    if (!providerID) return []
    const p = store.ocProviders.find(x => x.id === providerID)
    if (!p) return []
    const models = p.models || {}
    const list = Array.isArray(models)
      ? models.map(m => ({ id: m.id, name: m.name || m.id }))
      : Object.entries(models).map(([id, m]) => ({
          id,
          name: (m && (m.name || m.id)) || id
        }))
    return list
  }

  function onProviderChange(e) {
    const providerID = e.target.value
    store.ocSelectedProvider = providerID
    const opts = modelOptionsFor(providerID)
    const def = store.ocProviderDefaults[providerID]
    const next = (def && opts.find(o => o.id === def)?.id) || (opts[0]?.id ?? '')
    store.ocSelectedModel = next
  }

  function partDuration(part) {
    if (!part._meta?.time) return ''
    const { created, completed } = part._meta.time
    if (!created) return ''
    if (completed) {
      const ms = new Date(completed) - new Date(created)
      if (ms < 1000) return Math.round(ms) + 'ms'
      return (ms / 1000).toFixed(1) + 's'
    }
    return 'running…'
  }

  function modelLabel(providerID, modelID) {
    if (!providerID || !modelID) return ''
    const p = store.ocProviders.find(x => x.id === providerID)
    const pname = p?.name || providerID
    return pname + ' / ' + modelID
  }

  function agentIconKey(name) {
    return 'agent-' + (name || 'general')
  }

  async function loadMeta() {
    try {
      const [provData, agentList, cmdList] = await Promise.all([
        opencode.provider.list(),
        opencode.agent.list(),
        opencode.command ? opencode.command.list() : Promise.resolve([])
      ])
      const allProviders = provData?.all || []
      const connected = new Set(provData?.connected || [])
      const providers = connected.size
        ? allProviders.filter(p => connected.has(p.id))
        : allProviders
      const defaults = provData?.default || {}
      const agents = Array.isArray(agentList) ? agentList : []
      console.log('[oc] providers:', providers.length, 'agents:', agents.length, 'connected:', [...connected])
      store.ocProviders = providers
      store.ocAgentList = agents
      store.ocProviderDefaults = defaults
      commands = Array.isArray(cmdList) ? cmdList : []

      const selectedStillValid = providers.find(p => p.id === store.ocSelectedProvider)
      if (!selectedStillValid && providers.length) {
        const defKey = Object.keys(defaults).find(k => providers.find(p => p.id === k))
        store.ocSelectedProvider = defKey || providers[0].id
        store.ocSelectedModel = ''
      }
      if (store.ocSelectedProvider && !store.ocSelectedModel) {
        const opts = modelOptionsFor(store.ocSelectedProvider)
        const def = defaults[store.ocSelectedProvider]
        store.ocSelectedModel = (def && opts.find(o => o.id === def)?.id) || (opts[0]?.id ?? '')
      }
      if (!store.ocSelectedAgent && agents.length) {
        const primary = agents.find(a => a.mode === 'primary' || a.mode === 'all')
        store.ocSelectedAgent = (primary || agents[0]).name
      }
    } catch (err) {
      store.ocError = 'Failed to load metadata: ' + err.message
    }
  }

  async function loadFiles() {
    try {
      const entries = await api.get('/fs/list?path=/')
      const flat = []
      const walk = (nodes) => {
        if (!Array.isArray(nodes)) return
        nodes.forEach(n => {
          flat.push({ path: n.path, name: n.name, type: n.type })
          if (n.type === 'directory' && n.children) walk(n.children)
        })
      }
      walk(entries)
      files = flat
    } catch {}
  }

  onMount(async () => {
    await loadMeta()
    await loadFiles()
    if (!store.ocSnippets || store.ocSnippets.length === 0) {
      try {
        const raw = localStorage.getItem('oc-snippets')
        if (raw) store.ocSnippets = JSON.parse(raw)
        else {
          store.ocSnippets = [
            { label: 'review', content: 'Please review the code I just wrote for bugs, style issues, and missing tests.' },
            { label: 'commit', content: 'Write a clear, conventional commit message describing the staged changes.' },
            { label: 'explain', content: 'Explain this code in plain English, focusing on what it does and why.' },
            { label: 'tests', content: 'Write unit tests covering the main code paths and edge cases.' }
          ]
          localStorage.setItem('oc-snippets', JSON.stringify(store.ocSnippets))
        }
      } catch {}
    }
  })

  $effect(() => {
    if (store.ocActiveSession) {
      loadMessages()
    } else {
      store.ocMessages = []
    }
  })

  function groupByMessage(parts) {
    const groups = []
    const seen = new Map()
    parts.forEach(p => {
      const key = p._msgId || p.id
      if (!seen.has(key)) {
        const g = { meta: p._meta, parts: [] }
        seen.set(key, groups.length)
        groups.push(g)
      }
      groups[seen.get(key)].parts.push(p)
    })
    return groups
  }

  let grouped = $derived(groupByMessage(store.ocMessages))
</script>

<div class="oc-chat">
  <div class="oc-chat-header">
    <div class="oc-agent-tabs">
      {#each store.ocAgentList as agent}
        <button
          class="oc-agent-tab"
          class:active={store.ocSelectedAgent === agent.name}
          onclick={() => store.ocSelectedAgent = agent.name}
          title={agent.description || agent.name}>
          {agent.name}
        </button>
      {/each}
    </div>
    <div class="oc-selectors">
      <select
        class="oc-select"
        value={store.ocSelectedProvider}
        onchange={onProviderChange}
        disabled={!store.ocProviders.length}>
        {#if !store.ocProviders.length}
          <option value="">No providers</option>
        {/if}
        {#each store.ocProviders as p}
          <option value={p.id}>{p.name || p.id}</option>
        {/each}
      </select>
      <select
        class="oc-select"
        value={store.ocSelectedModel}
        onchange={(e) => store.ocSelectedModel = e.target.value}
        disabled={!modelOptionsFor(store.ocSelectedProvider).length}>
        {#if !modelOptionsFor(store.ocSelectedProvider).length}
          <option value="">No models</option>
        {/if}
        {#each modelOptionsFor(store.ocSelectedProvider) as m}
          <option value={m.id}>{m.name}</option>
        {/each}
      </select>
    </div>
  </div>

  <div class="oc-chat-messages" bind:this={messagesEl}>
    {#if loading}
      <div class="oc-loading">Loading messages...</div>
    {:else if store.ocMessages.length === 0}
      <div class="oc-loading">No messages yet</div>
    {:else}
      {#each grouped as group, i}
        {@const dur = partDuration(group.meta)}
        {@const prev = i > 0 ? grouped[i - 1] : null}
        {@const showMeta = group.meta?.role !== 'user' && (!prev || prev.meta?.role === 'user')}
        {#if group.meta?.role !== 'user'}
          <div class="oc-msg-group">
            {#if showMeta}
              <div class="oc-msg-meta">
                <span class="oc-msg-meta-icon"><Icon name="folder" /></span>
                <span class="oc-msg-meta-name">{modelLabel(group.meta?.providerID, group.meta?.modelID) || 'assistant'}</span>
                {#if group.meta?.agent}
                  <span class="oc-msg-meta-pill"><span class="oc-pill-icon"><Icon name={agentIconKey(group.meta.agent)} /></span>{group.meta.agent}</span>
                {/if}
                {#if dur}
                  <span class="oc-msg-meta-time">{dur}</span>
                {/if}
              </div>
            {/if}
            <div class="oc-msg-group-body">
              {#each group.parts as part (part.id || Math.random())}
                <OpenCodeMessage {part} messageMeta={{ ...group.meta, duration: dur }} sessionID={store.ocActiveSession?.id} messageParts={group.parts} cwd={group.meta?.cwd} />
              {/each}
            </div>
          </div>
        {:else}
          <div class="oc-msg-group user">
            <div class="oc-msg-group-body">
              {#each group.parts as part (part.id || Math.random())}
                <OpenCodeMessage {part} messageMeta={group.meta} sessionID={store.ocActiveSession?.id} messageParts={group.parts} cwd={group.meta?.cwd} />
              {/each}
            </div>
          </div>
        {/if}
      {/each}
    {/if}
  </div>

  <div class="oc-composer">
    {#if isShellMode(inputText)}
      <div class="oc-shell-hint">Shell command — runs locally via the webterm terminal</div>
    {:else}
      <div class="oc-composer-hint">
        <span><kbd>@</kbd> files/agents</span>
        <span><kbd>/</kbd> commands/skills</span>
        <span><kbd>!</kbd> shell</span>
        <span><kbd>#</kbd> snippets</span>
      </div>
    {/if}

    <div class="oc-composer-input-wrap">
      {#if popover.open}
        <div class="oc-popover">
          <div class="oc-popover-mode">
            {popover.mode === 'mention' ? 'Files & agents' : popover.mode === 'command' ? 'Commands' : 'Snippets'}
          </div>
          {#each popover.items as item, i}
            <button
              class="oc-popover-item"
              class:active={i === popover.cursor}
              onmousedown={(e) => { e.preventDefault(); popover.cursor = i; acceptPopover() }}>
              <span class="oc-popover-kind">{item.kind}</span>
              <span class="oc-popover-label">{item.label}</span>
              {#if item.desc}
                <span class="oc-popover-desc">{item.desc}</span>
              {/if}
            </button>
          {/each}
        </div>
      {/if}
      <textarea
        class="oc-input"
        bind:value={inputText}
        onkeydown={handleKeydown}
        oninput={onInputChange}
        placeholder={isShellMode(inputText) ? 'Enter shell command...' : 'Type a message...'}
        disabled={false}
        rows="2"></textarea>
    </div>

    <div class="oc-composer-footer">
      <div class="oc-composer-footer-left">
        <button class="oc-icon-btn" title="Attach" type="button">+</button>
        <button class="oc-icon-btn" title="Fullscreen" type="button">⤢</button>
        <button class="oc-icon-btn" title="Voice" type="button">🎤</button>
      </div>
      <div class="oc-composer-footer-right">
        <span class="oc-composer-model">
          {modelLabel(store.ocSelectedProvider, store.ocSelectedModel) || 'no model'}
        </span>
        {#if store.ocSelectedAgent}
          <span class="oc-composer-agent">
            ◆ {store.ocSelectedAgent}
          </span>
        {/if}
        {#if sending}
          <button class="oc-stop-btn" onclick={abort} title="Stop generation">■</button>
        {:else}
          <button class="oc-send-btn" onclick={sendMessage} disabled={!inputText.trim() || !store.ocActiveSession}>Send</button>
        {/if}
      </div>
    </div>
  </div>

  {#if store.ocError}
    <div class="oc-error">{store.ocError}</div>
  {/if}
</div>

<style>
  .oc-chat { display: flex; flex-direction: column; flex: 1; overflow: hidden; min-height: 0; font-size: 14px; font-family: inherit; }
  .oc-chat-header {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 8px 16px 0;
    border-bottom: 1px solid var(--theme-border);
    background: var(--theme-bg);
  }
  .oc-agent-tabs { display: flex; gap: 4px; overflow-x: auto; padding-bottom: 2px; }
  .oc-agent-tab {
    border: none;
    background: transparent;
    color: var(--theme-muted);
    padding: 4px 10px;
    border-radius: 6px 6px 0 0;
    font-size: 14px;
    font-family: inherit;
    cursor: pointer;
    border-bottom: 2px solid transparent;
    transition: all 0.15s;
    white-space: nowrap;
  }
  .oc-agent-tab:hover { color: var(--theme-bg-f); background: var(--theme-accent); }
  .oc-agent-tab.active { color: var(--theme-primary); border-bottom-color: var(--theme-primary); }
  .oc-selectors { display: flex; gap: 6px; padding-bottom: 8px; }
  .oc-select {
    flex: 1;
    padding: 4px 6px;
    border: 1px solid var(--theme-border);
    border-radius: 4px;
    background: var(--theme-card);
    color: var(--theme-bg-f);
    font-family: inherit;
    font-size: 14px;
    outline: none;
    cursor: pointer;
    min-width: 0;
  }
  .oc-select:focus { border-color: var(--theme-primary); }
  .oc-select:disabled { opacity: 0.5; cursor: not-allowed; }

  .oc-chat-messages { flex: 1; overflow-y: auto; padding: 16px 24px; }
  .oc-loading { color: var(--theme-muted); font-size: 14px; text-align: center; padding: 32px 8px; }

  .oc-msg-group {
    margin-bottom: 0;
    max-width: 800px;
  }
  .oc-msg-group.user {
    margin-left: auto;
    background: rgba(37, 99, 235, 0.08);
    border: 1px solid rgba(37, 99, 235, 0.2);
    border-radius: 8px;
    padding: 8px 12px;
    width: fit-content;
  }
  :global(.dark) .oc-msg-group.user {
    background: rgba(96, 165, 250, 0.1);
    border-color: rgba(96, 165, 250, 0.25);
  }
  .oc-msg-meta {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-bottom: 6px;
    padding-bottom: 6px;
    border-bottom: 1px solid var(--theme-border);
  }
  .oc-msg-meta-name {
    font-size: 14px;
    font-weight: 600;
    color: var(--theme-bg-f);
  }
  .oc-msg-meta-icon {
    font-size: 14px;
    margin-right: 2px;
    filter: grayscale(1);
  }
  .oc-msg-meta-pill {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    font-size: 14px;
    padding: 2px 7px;
    border-radius: 10px;
    background: rgba(139, 92, 246, 0.12);
    color: #8b5cf6;
    font-weight: 600;
  }
  .oc-pill-icon {
    font-size: 14px;
    flex-shrink: 0;
  }
  .oc-msg-meta-time {
    font-size: 14px;
    color: var(--theme-muted);
    margin-left: auto;
    font-variant-numeric: tabular-nums;
  }
  .oc-msg-group-body { display: flex; flex-direction: column; gap: 0; }

  .oc-composer {
    border-top: 1px solid var(--theme-border);
    background: var(--theme-bg);
    padding: 8px 24px 14px;
  }
  .oc-composer-hint {
    display: flex;
    gap: 14px;
    font-size: 14px;
    color: var(--theme-muted);
    margin-bottom: 6px;
  }
  .oc-composer-hint kbd {
    font-family: inherit;
    background: var(--theme-card);
    border: 1px solid var(--theme-border);
    border-radius: 3px;
    padding: 0 4px;
    font-size: 14px;
    color: var(--theme-bg-f);
    margin-right: 3px;
  }
  .oc-shell-hint {
    font-size: 14px;
    color: #f59e0b;
    margin-bottom: 6px;
    padding: 4px 8px;
    background: rgba(245, 158, 11, 0.08);
    border: 1px solid rgba(245, 158, 11, 0.2);
    border-radius: 4px;
  }
  .oc-composer-input-wrap {
    position: relative;
  }
  .oc-input {
    width: 100%;
    padding: 10px 12px;
    border: 1px solid var(--theme-border);
    border-radius: 8px;
    background: var(--theme-card);
    color: var(--theme-bg-f);
    font-family: inherit;
    font-size: 14px;
    resize: none;
    outline: none;
    transition: border-color 0.15s;
    line-height: 1.4;
    box-sizing: border-box;
  }
  .oc-input:focus { border-color: var(--theme-primary); }
  .oc-popover {
    position: absolute;
    bottom: calc(100% + 6px);
    left: 0;
    right: 0;
    max-height: 280px;
    overflow-y: auto;
    background: var(--theme-card);
    border: 1px solid var(--theme-border);
    border-radius: 8px;
    box-shadow: 0 -4px 12px rgba(0, 0, 0, 0.15);
    z-index: 10;
  }
  .oc-popover-mode {
    padding: 6px 10px;
    font-size: 14px;
    text-transform: uppercase;
    letter-spacing: 0.5px;
    color: var(--theme-muted);
    border-bottom: 1px solid var(--theme-border);
  }
  .oc-popover-item {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    padding: 6px 10px;
    border: none;
    background: transparent;
    color: var(--theme-bg-f);
    text-align: left;
    cursor: pointer;
    font-family: inherit;
    font-size: 14px;
  }
  .oc-popover-item:hover,
  .oc-popover-item.active { background: var(--theme-accent); }
  .oc-popover-kind {
    font-size: 14px;
    text-transform: uppercase;
    letter-spacing: 0.3px;
    padding: 1px 5px;
    background: var(--theme-bg);
    border: 1px solid var(--theme-border);
    border-radius: 3px;
    color: var(--theme-muted);
  }
  .oc-popover-label { font-weight: 600; }
  .oc-popover-desc {
    margin-left: auto;
    font-size: 14px;
    color: var(--theme-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 60%;
  }
  .oc-composer-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 8px;
  }
  .oc-composer-footer-left,
  .oc-composer-footer-right {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .oc-icon-btn {
    background: transparent;
    border: none;
    color: var(--theme-muted);
    cursor: pointer;
    padding: 4px 6px;
    border-radius: 4px;
    font-size: 14px;
  }
  .oc-icon-btn:hover { background: var(--theme-accent); color: var(--theme-bg-f); }
  .oc-composer-model {
    font-size: 14px;
    color: var(--theme-muted);
  }
  .oc-composer-agent {
    font-size: 14px;
    color: #8b5cf6;
    padding: 1px 6px;
    background: rgba(139, 92, 246, 0.1);
    border: 1px solid rgba(139, 92, 246, 0.2);
    border-radius: 3px;
  }
  .oc-send-btn {
    padding: 6px 16px;
    border: none;
    border-radius: 6px;
    background: var(--theme-primary);
    color: var(--theme-primary-f);
    font-size: 14px;
    font-family: inherit;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.15s;
  }
  .oc-send-btn:hover:not(:disabled) { filter: brightness(1.1); }
  .oc-send-btn:disabled { opacity: 0.4; cursor: not-allowed; }
  .oc-stop-btn {
    padding: 6px 10px;
    border: none;
    border-radius: 6px;
    background: #ef4444;
    color: white;
    font-size: 14px;
    cursor: pointer;
    transition: all 0.15s;
    line-height: 1;
  }
  .oc-stop-btn:hover { background: #dc2626; }
  .oc-error { padding: 6px 16px; background: rgba(239, 68, 68, 0.1); color: #ef4444; font-size: 14px; border-top: 1px solid var(--theme-border); }
</style>
