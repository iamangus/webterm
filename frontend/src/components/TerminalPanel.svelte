<script>
  import { onMount } from 'svelte'
  import { store } from '../lib/stores.svelte.js'

  let containerEl
  let tabs = $state([{ id: 1, label: 'Terminal', term: null, fit: null, ws: null, el: null }])
  let activeId = $state(1)
  let counter = $state(1)
  let TermClass = null
  let FitAddonClass = null
  let WebLinksAddonClass = null
  let activeFit = $state(null)
  let activeWs = $state(null)

  function doFit() {
    console.log('[doFit] called, activeFit:', !!activeFit)
    if (!activeFit) return
    try {
      const dims = activeFit.fit()
      if (dims) {
        console.log('[doFit] cols:', dims.cols, 'rows:', dims.rows, 'wsOpen:', activeWs?.readyState === WebSocket.OPEN, 'wsState:', activeWs?.readyState)
        if (activeWs?.readyState === WebSocket.OPEN) {
          const msg = JSON.stringify({ type: 'resize', cols: dims.cols, rows: dims.rows })
          console.log('[doFit] sending resize:', msg)
          activeWs.send(msg)
        }
      }
    } catch {}
  }

  $effect(() => {
    if (!containerEl) return
    const observer = new ResizeObserver(() => doFit())
    observer.observe(containerEl)
    return () => observer.disconnect()
  })

  $effect(() => {
    store.terminalHeight
    store.sidebarWidth
    activeFit
    requestAnimationFrame(() => doFit())
  })

  onMount(async () => {
    await import('@xterm/xterm/css/xterm.css')
    const xterm = await import('@xterm/xterm')
    const fit = await import('@xterm/addon-fit')
    const links = await import('@xterm/addon-web-links')
    TermClass = xterm.Terminal
    FitAddonClass = fit.FitAddon
    WebLinksAddonClass = links.WebLinksAddon
    createTerminal(1)
  })

  function mainTheme() {
    return store.isDark ? {
      background: '#0c0c0c',
      foreground: '#e5e5e5',
      cursor: '#e5e5e5',
      selectionBackground: '#27272a',
      black: '#18181b', red: '#f87171', green: '#4ade80', yellow: '#facc15',
      blue: '#60a5fa', magenta: '#c084fc', cyan: '#22d3ee', white: '#e5e5e5',
      brightBlack: '#3f3f46', brightRed: '#f87171', brightGreen: '#4ade80',
      brightYellow: '#facc15', brightBlue: '#60a5fa', brightMagenta: '#c084fc',
      brightCyan: '#22d3ee', brightWhite: '#ffffff',
    } : {
      background: '#ffffff',
      foreground: '#1a1a1a',
      cursor: '#1a1a1a',
      selectionBackground: '#f3f4f6',
      black: '#1a1a1a', red: '#dc2626', green: '#16a34a', yellow: '#ca8a04',
      blue: '#2563eb', magenta: '#9333ea', cyan: '#0891b2', white: '#e5e5e5',
      brightBlack: '#6b7280', brightRed: '#dc2626', brightGreen: '#16a34a',
      brightYellow: '#ca8a04', brightBlue: '#2563eb', brightMagenta: '#9333ea',
      brightCyan: '#0891b2', brightWhite: '#ffffff',
    }
  }

  function createTerminal(id) {
    if (!TermClass) return
    const el = document.createElement('div')
    el.style.height = '100%'
    el.style.display = 'block'
    containerEl.appendChild(el)

    const term = new TermClass({
      cursorBlink: true,
      fontSize: 13,
      fontFamily: 'Menlo, Monaco, Consolas, monospace',
      theme: mainTheme(),
      allowProposedApi: true,
    })

    const fitAddon = new FitAddonClass()
    term.loadAddon(fitAddon)
    term.loadAddon(new WebLinksAddonClass())
    term.open(el)

    const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
    const ws = new WebSocket(protocol + '//' + location.host + '/api/terminal/ws')
    ws.binaryType = 'arraybuffer'

    ws.onopen = () => {
      term.onData((data) => ws.send(new TextEncoder().encode(data)))
      doFit()
    }
    ws.onmessage = (event) => {
      const data = event.data
      if (data instanceof ArrayBuffer) term.write(new Uint8Array(data))
      else term.write(data)
    }
    ws.onclose = () => term.write('\r\n\x1b[90m[disconnected]\x1b[0m\r\n')

    const tab = tabs.find(t => t.id === id)
    if (tab) {
      tab.term = term
      tab.fit = fitAddon
      tab.ws = ws
      tab.el = el
      activeFit = fitAddon
      activeWs = ws
    }
    switchTab(id)
  }

  function switchTab(id) {
    activeId = id
    tabs.forEach(t => {
      if (t.el) t.el.style.display = t.id === id ? 'block' : 'none'
    })
    const tab = tabs.find(t => t.id === id)
    if (tab && !tab.term) {
      createTerminal(id)
    } else {
      activeFit = tab?.fit || null
      activeWs = tab?.ws || null
    }
  }

  function addTab() {
    counter++
    const id = counter
    tabs = [...tabs, { id, label: 'Term ' + id, term: null, fit: null, ws: null, el: null }]
    switchTab(id)
  }

  function closeTab(id, e) {
    e.stopPropagation()
    const tab = tabs.find(t => t.id === id)
    if (tab) {
      try { tab.ws?.close() } catch {}
      try { tab.term?.dispose() } catch {}
      if (tab.el?.parentNode) tab.el.parentNode.removeChild(tab.el)
    }
    tabs = tabs.filter(t => t.id !== id)
    if (tabs.length === 0) {
      tabs = [{ id: 1, label: 'Terminal', term: null, fit: null, ws: null, el: null }]
      counter = 1
      activeId = 1
      createTerminal(1)
    } else if (activeId === id) {
      switchTab(tabs[0].id)
    }
  }

  $effect(() => {
    tabs.forEach(t => {
      if (t.term) {
        t.term.options.theme = mainTheme()
        try { t.term.refresh(0, t.term.rows - 1) } catch {}
      }
    })
  })
</script>

<div class="terminal-panel" class:hidden={!store.terminalVisible} style="height: {store.terminalHeight}px">
  <div class="tp-header">
    <div class="tp-tabs">
      {#each tabs as tab}
        <div
          class="tp-tab"
          class:active={activeId === tab.id}
          onclick={() => switchTab(tab.id)}>
          <span class="tab-name">{tab.label}</span>
          <span class="tab-close" onclick={(e) => closeTab(tab.id, e)}>×</span>
        </div>
      {/each}
      <button class="tp-tab tp-tab-add" onclick={addTab}>+</button>
    </div>
    <div class="tp-actions">
      <button class="tp-btn" onclick={() => store.terminalVisible = !store.terminalVisible} title="Close Terminal">✕</button>
    </div>
  </div>
  <div class="tp-container" bind:this={containerEl}></div>
</div>

<style>
  .terminal-panel {
    display: flex;
    flex-direction: column;
    min-height: 100px;
    background: var(--theme-bg);
    border-top: 1px solid var(--theme-border);
    box-shadow: 0 -4px 20px rgba(0,0,0,0.06);
  }
  :global(.dark) .terminal-panel {
    box-shadow: 0 -4px 20px rgba(0,0,0,0.35);
  }
  .terminal-panel.hidden {
    display: none;
  }
  .tp-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--theme-border);
    min-height: var(--terminal-header-height);
    background: var(--theme-card);
  }
  .tp-tabs {
    display: flex;
    align-items: flex-end;
    gap: 2px;
    padding: 4px 0 0 8px;
    height: 100%;
  }
  .tp-tab {
    border: none;
    background: transparent;
    cursor: pointer;
    padding: 6px 12px 8px;
    font-size: 12px;
    border-radius: 6px 6px 0 0;
    color: var(--theme-muted);
    font-family: inherit;
    margin-bottom: -1px;
    display: inline-flex;
    align-items: center;
    gap: 4px;
    transition: all 0.15s;
  }
  .tp-tab:hover {
    background: var(--theme-accent);
    color: var(--theme-bg-f);
  }
  .tp-tab.active {
    color: var(--theme-bg-f);
    background: var(--theme-bg);
    border: 1px solid var(--theme-border);
    border-bottom-color: var(--theme-bg);
  }
  .tp-tab-add {
    padding: 6px 10px;
  }
  .tab-close {
    opacity: 0;
    transition: opacity 0.15s;
    font-size: 14px;
    line-height: 1;
    margin-left: 2px;
  }
  .tp-tab:hover .tab-close,
  .tp-tab.active .tab-close {
    opacity: 1;
  }
  .tp-actions {
    display: flex;
    gap: 4px;
    padding-right: 8px;
  }
  .tp-btn {
    background: transparent;
    border: none;
    color: var(--theme-muted);
    cursor: pointer;
    width: 24px;
    height: 24px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 4px;
    font-size: 14px;
  }
  .tp-btn:hover {
    background: var(--theme-accent);
    color: var(--theme-bg-f);
  }
  .tp-container {
    flex: 1;
    overflow: hidden;
    padding: 6px 10px;
  }
  .tp-container :global(.xterm) {
    height: 100%;
  }
</style>
