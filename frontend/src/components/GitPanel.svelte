<script>
  import { api } from '../lib/api.js'
  import { store, openFile } from '../lib/stores.svelte.js'

  let status = $state(null)
  let loading = $state(true)

  $effect(() => {
    if (store.activePanel === 'git') {
      loadStatus()
    }
  })

  async function loadStatus() {
    loading = true
    try {
      const data = await api.get('/git/status')
      status = data
      if (data.branch) store.branch = data.branch
    } catch {
      status = null
    }
    loading = false
  }
</script>

<div class="git-panel">
  <div class="git-header">
    <span>Source Control</span>
  </div>
  <div class="git-body">
    {#if loading}
      <div class="git-loading">Loading...</div>
    {:else if !status}
      <div class="git-empty">Not a git repository</div>
    {:else}
      {#if status.staged && status.staged.length > 0}
        <div class="git-section-title">Staged Changes ({status.staged.length})</div>
        {#each status.staged as f}
          <GitFileItem {f} {openFile} />
        {/each}
      {/if}
      {#if status.modified && status.modified.length > 0}
        <div class="git-section-title">Changes ({status.modified.length})</div>
        {#each status.modified as f}
          <GitFileItem {f} {openFile} />
        {/each}
      {/if}
      {#if status.untracked && status.untracked.length > 0}
        <div class="git-section-title">Untracked ({status.untracked.length})</div>
        {#each status.untracked as f}
          <GitFileItem {f} {openFile} />
        {/each}
      {/if}
    {/if}
  </div>
</div>

{#snippet GitFileItem({ f })}
  <div class="git-file" onclick={() => openFile(f.path)}>
    <span>{f.name}</span>
    <span class="git-file-status {f.status}">{f.status}</span>
  </div>
{/snippet}

<style>
  .git-panel {
    display: flex;
    flex-direction: column;
    height: 100%;
  }
  .git-header {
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
  .git-body {
    flex: 1;
    overflow-y: auto;
    padding: 12px;
    font-size: 13px;
  }
  .git-loading, .git-empty {
    color: var(--theme-muted);
    padding: 8px;
  }
  .git-section-title {
    font-weight: 600;
    padding: 8px 0;
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.5px;
    color: var(--theme-muted);
  }
  .git-file {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 4px 8px;
    cursor: pointer;
    border-radius: 6px;
    transition: background 0.1s;
    color: var(--theme-bg-f);
  }
  .git-file:hover {
    background: var(--theme-accent);
  }
  .git-file-status {
    font-size: 10px;
    font-weight: 600;
    padding: 2px 8px;
    border-radius: 10px;
    text-transform: uppercase;
    letter-spacing: 0.3px;
  }
  .git-file-status.modified { color: #ca8a04; background: rgba(202, 138, 4, 0.1); }
  .git-file-status.added { color: #16a34a; background: rgba(22, 163, 74, 0.1); }
  .git-file-status.deleted { color: #dc2626; background: rgba(220, 38, 38, 0.1); }
  .git-file-status.untracked { color: #16a34a; background: rgba(22, 163, 74, 0.1); }
</style>
