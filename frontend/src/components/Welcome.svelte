<script>
  import { store, openFile, showModal } from '../lib/stores.svelte.js'

  function showNewFileModal() {
    showModal(
      'New File',
      '',
      [
        { text: 'Cancel', action: 'close' },
        { text: 'Create', primary: true, action: 'createNewFile' },
      ]
    )
  }

  function showNewFolderModal() {
    showModal(
      'New Folder',
      '',
      [
        { text: 'Cancel', action: 'close' },
        { text: 'Create', primary: true, action: 'createNewFolder' },
      ]
    )
  }
</script>

<div class="welcome-content">
  <h1>WebTerm</h1>
  <p>Open a file from the explorer to start editing</p>
  <div class="welcome-actions">
    <button class="welcome-btn primary" onclick={showNewFileModal}>
      <span style="font-weight:bold">+</span> New File
    </button>
    <button class="welcome-btn" onclick={() => store.activePanel = 'terminal'}>
      <span>▸</span> Terminal
    </button>
  </div>
  <div class="welcome-shortcuts">
    <div class="welcome-shortcut"><kbd>Ctrl+P</kbd> Quick open</div>
    <div class="welcome-shortcut"><kbd>Ctrl+`</kbd> Toggle terminal</div>
  </div>
</div>

<style>
  .welcome-content {
    text-align: center;
    padding: 60px;
  }
  .welcome-content h1 {
    font-size: 48px;
    font-weight: 200;
    letter-spacing: -2px;
    color: var(--theme-bg-f);
    margin: 0;
  }
  .welcome-content p {
    font-size: 16px;
    color: var(--theme-muted);
    margin-top: 12px;
  }
  .welcome-actions {
    display: flex;
    gap: 12px;
    justify-content: center;
    margin-top: 32px;
  }
  .welcome-btn {
    padding: 10px 20px;
    border-radius: 8px;
    border: 1px solid var(--theme-border);
    background: var(--theme-card);
    color: var(--theme-bg-f);
    font-size: 14px;
    cursor: pointer;
    transition: all 0.15s;
    display: flex;
    align-items: center;
    gap: 8px;
    font-family: inherit;
  }
  .welcome-btn:hover {
    background: var(--theme-accent);
    transform: translateY(-1px);
  }
  .welcome-btn.primary {
    background: var(--theme-primary);
    border-color: var(--theme-primary);
    color: var(--theme-primary-f);
  }
  .welcome-btn.primary:hover {
    opacity: 0.9;
  }
  .welcome-shortcuts {
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin-top: 40px;
    align-items: center;
  }
  .welcome-shortcut {
    display: flex;
    align-items: center;
    gap: 12px;
    font-size: 14px;
    color: var(--theme-muted);
  }
  .welcome-shortcut kbd {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 4px 10px;
    border-radius: 6px;
    border: 1px solid var(--theme-border);
    background: var(--theme-card);
    color: var(--theme-bg-f);
    font-family: ui-monospace, monospace;
    font-size: 12px;
    min-width: 28px;
  }
</style>
