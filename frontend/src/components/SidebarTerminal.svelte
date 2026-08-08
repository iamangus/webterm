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
    if (!activeFit) return
    try {
      const dims = activeFit.fit()
      if (dims && activeWs?.readyState === WebSocket.OPEN) {
        activeWs.send(JSON.stringify({ type: 'resize', cols: dims.cols, rows: dims.rows }))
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

  function theme() {
    return store.isDark ? {
      background: 'transparent',
      foreground: '#e5e5e5',
      cursor: '#e5e5e5',
      selectionBackground: '#27272a',
      black: '#18181b', red: '#f87171', green: '#4ade80', yellow: '#facc15',
      blue: '#60a5fa', magenta: '#c084fc', cyan: '#22d3ee', white: '#e5e5e5',
      brightBlack: '#3f3f46', brightRed: '#f87171', brightGreen: '#4ade80',
      brightYellow: '#facc15', brightBlue: '#60a5fa', brightMagenta: '#c084fc',
      brightCyan: '#22d3ee', brightWhite: '#ffffff',
    } : {
      background: 'transparent',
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
      fontSize: 12,
      fontFamily: 'Menlo, Monaco, Consolas, monospace',
      theme: theme(),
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
      requestAnimationFrame(() => doFit())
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

  $effect(() => {
    tabs.forEach(t => {
      if (t.term) {
        t.term.options.theme = theme()
        try { t.term.refresh(0, t.term.rows - 1) } catch {}
      }
    })
  })
</script>

<div class="sidebar-terminal">
  <div class="st-header">
    <span>Terminal</span>
    <button class="st-header-btn" onclick={addTab} title="New Terminal">+</button>
  </div>
  <div class="st-tabs">
    {#each tabs as tab}
      <button
        class="st-tab"
        class:active={activeId === tab.id}
        onclick={() => switchTab(tab.id)}>
        {tab.label}
      </button>
    {/each}
    <button class="st-tab st-tab-add" onclick={addTab}>+</button>
  </div>
  <div class="st-container" bind:this={containerEl}></div>
</div>

<style>
  .sidebar-terminal {
    display: flex;
    flex-direction: column;
    height: 100%;
  }
  .st-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 14px;
    font-size: 11px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.5px;
    color: var(--theme-muted);
    border-bottom: 1px solid var(--theme-border);
    min-height: 40px;
  }
  .st-header-btn {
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
  .st-header-btn:hover {
    background: var(--theme-accent);
    color: var(--theme-bg-f);
  }
  .st-tabs {
    display: flex;
    align-items: flex-end;
    gap: 2px;
    padding: 4px 0 0 8px;
    border-bottom: 1px solid var(--theme-border);
  }
  .st-tab {
    border: none;
    background: transparent;
    cursor: pointer;
    padding: 6px 12px 8px;
    font-size: 12px;
    border-radius: 6px 6px 0 0;
    color: var(--theme-muted);
    font-family: inherit;
    margin-bottom: -1px;
  }
  .st-tab:hover {
    background: var(--theme-accent);
    color: var(--theme-bg-f);
  }
  .st-tab.active {
    color: var(--theme-bg-f);
    background: var(--theme-bg);
    border: 1px solid var(--theme-border);
    border-bottom-color: var(--theme-bg);
  }
  .st-tab-add {
    padding: 6px 10px;
  }
  .st-container {
    flex: 1;
    overflow: hidden;
    padding: 6px 10px;
  }
  .st-container :global(.xterm) {
    height: 100%;
  }
</style>
