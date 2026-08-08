<script>
  import TreeItem from './TreeItem.svelte'
  import { api } from '../lib/api.js'
  import { openFile, showModal } from '../lib/stores.svelte.js'

  let expanded = $state({})
  let children = $state({})
  let selectedPath = $state('')

  function getPathFromURL() {
    const pathname = window.location.pathname
    const prefix = '/~/'
    if (pathname.startsWith(prefix)) {
      const rel = pathname.slice(prefix.length)
      return '/' + (rel || '')
    }
    return '/'
  }

  const rootPath = getPathFromURL()

  $effect(() => {
    loadDir(rootPath)
  })

  async function loadDir(path) {
    try {
      const entries = await api.get('/fs/list?path=' + encodeURIComponent(path))
      children = { ...children, [path]: entries }
    } catch (err) {
      children = { ...children, [path]: [] }
    }
  }

  function toggleDir(path) {
    if (expanded[path]) {
      expanded[path] = false
    } else {
      expanded[path] = true
      if (!children[path]) loadDir(path)
    }
  }

  function handleFileClick(path, isDir) {
    if (isDir) {
      toggleDir(path)
    } else {
      selectedPath = path
      openFile(path)
    }
  }

  function getFileColor(name) {
    const ext = name.split('.').pop()?.toLowerCase()
    const map = { go: '#22d3ee', js: '#facc15', ts: '#60a5fa', tsx: '#60a5fa', py: '#60a5fa', rs: '#fb923c', rb: '#f87171', html: '#f97316', css: '#3b82f6', md: '#2563eb', json: '#eab308', yml: '#f87171', yaml: '#f87171', sh: '#22c55e', sql: '#fbbf24', mod: '#22d3ee', sum: '#22d3ee' }
    return map[ext] || 'var(--theme-muted)'
  }

  function collapseAll() {
    expanded = {}
    children = {}
    loadDir(rootPath)
  }

  function newFileModal() {
    showModal('New File', '', [{ text: 'Cancel', action: 'close' }, { text: 'Create', primary: true, action: 'createNewFile' }])
  }

  function newFolderModal() {
    showModal('New Folder', '', [{ text: 'Cancel', action: 'close' }, { text: 'Create', primary: true, action: 'createNewFolder' }])
  }
</script>

<div class="file-tree">
  <div class="tree-header">
    <span>Explorer</span>
    <div class="tree-actions">
      <button class="tree-header-btn" onclick={newFileModal} title="New File">+</button>
      <button class="tree-header-btn" onclick={newFolderModal} title="New Folder">⊞</button>
      <button class="tree-header-btn" onclick={collapseAll} title="Collapse All">−</button>
    </div>
  </div>
  <div class="tree-body">
    {#each children[rootPath] || [] as entry (entry.path)}
      <TreeItem {entry} {expanded} {children} {selectedPath} {handleFileClick} {getFileColor} {loadDir} />
    {/each}
  </div>
</div>

<style>
  .file-tree {
    display: flex;
    flex-direction: column;
    height: 100%;
  }
  .tree-header {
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
  .tree-actions {
    display: flex;
    gap: 4px;
  }
  .tree-header-btn {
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
  .tree-header-btn:hover {
    background: var(--theme-accent);
    color: var(--theme-bg-f);
  }
  .tree-body {
    flex: 1;
    overflow-y: auto;
    overflow-x: hidden;
    padding: 6px;
  }
</style>
