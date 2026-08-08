<script>
  import { onMount } from 'svelte'
  import ActivityBar from './components/ActivityBar.svelte'
  import Sidebar from './components/Sidebar.svelte'
  import EditorArea from './components/EditorArea.svelte'
  import TerminalPanel from './components/TerminalPanel.svelte'
  import StatusBar from './components/StatusBar.svelte'
  import Modal from './components/Modal.svelte'
  import ContextMenu from './components/ContextMenu.svelte'
  import { store } from './lib/stores.svelte.js'
  import { opencode } from './lib/opencode-api.js'

  let sidebarResizing = $state(false)
  let terminalResizing = $state(false)
  let sidebarEl
  let terminalPanelEl
  let mainAreaEl

  onMount(async () => {
    try {
      store.ocStatus = await opencode.status()
    } catch {}
  })

  function initResizers() {
    document.addEventListener('mousemove', (e) => {
      if (sidebarResizing) {
        const newWidth = e.clientX - 48
        if (newWidth >= 180 && newWidth <= 500) {
          store.sidebarWidth = newWidth
        }
      }
      if (terminalResizing) {
        if (!mainAreaEl) return
        const rect = mainAreaEl.getBoundingClientRect()
        const newHeight = rect.bottom - e.clientY
        if (newHeight >= 100 && newHeight <= rect.height - 100) {
          store.terminalHeight = newHeight
        }
      }
    })

    document.addEventListener('mouseup', () => {
      if (sidebarResizing || terminalResizing) {
        sidebarResizing = false
        terminalResizing = false
        document.body.style.cursor = ''
        document.body.style.userSelect = ''
      }
    })
  }

  $effect(() => {
    initResizers()
  })

  function toggleTerminal() {
    store.terminalVisible = !store.terminalVisible
  }

  $effect(() => {
    const handler = (e) => {
      if ((e.ctrlKey || e.metaKey) && e.key === '`') {
        e.preventDefault()
        toggleTerminal()
      }
    }
    document.addEventListener('keydown', handler)
    return () => document.removeEventListener('keydown', handler)
  })
</script>

<div class="ide-layout" class:terminal-fullscreen={store.terminalFullscreen}>
  <ActivityBar />
  <Sidebar bind:this={sidebarEl} />
  <div
    class="sidebar-resizer"
    onmousedown={(e) => {
      sidebarResizing = true
      document.body.style.cursor = 'col-resize'
      document.body.style.userSelect = 'none'
      e.preventDefault()
    }}>
  </div>
  <div class="main-area" bind:this={mainAreaEl}>
    <EditorArea />
    <div
      class="terminal-resizer"
      onmousedown={(e) => {
        terminalResizing = true
        document.body.style.cursor = 'row-resize'
        document.body.style.userSelect = 'none'
        e.preventDefault()
      }}>
    </div>
    <TerminalPanel bind:this={terminalPanelEl} />
  </div>
</div>
<StatusBar />
<Modal />
<ContextMenu />

<style>
  .ide-layout {
    display: flex;
    flex: 1;
    min-height: 0;
  }
  .sidebar-resizer {
    width: 1px;
    cursor: col-resize;
    background: var(--theme-border);
    transition: width 0.15s, background 0.15s;
    flex-shrink: 0;
  }
  .sidebar-resizer:hover {
    width: 3px;
    background: var(--theme-primary);
  }
  .main-area {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-width: 0;
    overflow: hidden;
    background: var(--theme-bg);
  }
  .terminal-resizer {
    height: 1px;
    cursor: row-resize;
    background: var(--theme-border);
    transition: height 0.15s, background 0.15s;
    flex-shrink: 0;
  }
  .terminal-resizer:hover {
    height: 3px;
    background: var(--theme-primary);
  }
</style>
