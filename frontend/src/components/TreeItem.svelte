<script>
  import { Folder, FileText, ChevronRight } from 'lucide-svelte'
  import { showModal, showCtxMenu } from '../lib/stores.svelte.js'
  import { api } from '../lib/api.js'

  let { entry, expanded, children, selectedPath, handleFileClick, getFileColor, loadDir } = $props()

  function handleClick() {
    handleFileClick(entry.path, entry.is_dir)
  }

  function handleKeydown(e) {
    if (e.key === 'Enter') handleFileClick(entry.path, entry.is_dir)
  }

  function handleCtx(e) {
    const parentPath = entry.path.split('/').slice(0, -1).join('/') || '/'
    showCtxMenu(e, [
      { label: 'Copy Path', action: () => navigator.clipboard.writeText(entry.path) },
      { sep: true },
      entry.is_dir
        ? { label: 'New File...', action: () => showModal('New File', '', [{ text: 'Cancel', action: 'close' }, { text: 'Create', primary: true, action: 'createNewFile' }]) }
        : { label: 'Delete', action: () => api.post('/fs/delete', { path: entry.path }).then(() => loadDir(parentPath)) },
    ])
  }
</script>

<div class="tree-item">
  <div
    class="tree-item-row"
    class:selected={selectedPath === entry.path}
    onclick={handleClick}
    oncontextmenu={handleCtx}
    role="treeitem"
    tabindex="0"
    onkeydown={handleKeydown}>
    {#if entry.is_dir}
      <span class="tree-chevron" class:expanded={expanded[entry.path]}>
        <ChevronRight size={12} />
      </span>
      <span class="tree-icon" style="color: #facc15">
        <Folder size={14} />
      </span>
    {:else}
      <span class="tree-chevron-placeholder"></span>
      <span class="tree-icon" style="color: {getFileColor(entry.name)}">
        <FileText size={14} />
      </span>
    {/if}
    <span class="tree-name">{entry.name}</span>
  </div>
  {#if entry.is_dir && expanded[entry.path]}
    <div class="tree-children" role="group">
      {#each children[entry.path] || [] as child (child.path)}
        <svelte:self entry={child} {expanded} {children} {selectedPath} {handleFileClick} {getFileColor} {loadDir} />
      {/each}
    </div>
  {/if}
</div>

<style>
  .tree-item-row {
    display: flex;
    align-items: center;
    gap: 2px;
    padding: 3px 8px;
    font-size: 13px;
    border-radius: 5px;
    cursor: pointer;
    user-select: none;
    transition: background 0.1s;
    color: var(--theme-bg-f);
  }
  .tree-item-row:hover {
    background: var(--theme-accent);
  }
  .tree-item-row.selected {
    background: rgba(37, 99, 235, 0.12);
    box-shadow: inset 2px 0 0 0 var(--theme-primary);
  }
  :global(.dark) .tree-item-row.selected {
    background: rgba(96, 165, 250, 0.15);
  }
  .tree-chevron {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 14px;
    height: 14px;
    color: var(--theme-muted);
    transition: transform 0.15s;
    flex-shrink: 0;
  }
  .tree-chevron.expanded {
    transform: rotate(90deg);
  }
  .tree-chevron-placeholder {
    width: 14px;
    flex-shrink: 0;
  }
  .tree-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 16px;
    height: 16px;
    flex-shrink: 0;
  }
  .tree-name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    margin-left: 2px;
  }
  .tree-children {
    padding-left: 14px;
    border-left: 1px dashed var(--theme-border);
    margin-left: 6px;
  }
</style>
