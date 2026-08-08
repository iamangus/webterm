<script>
  import { store, closeModal, saveFile, openFile } from '../lib/stores.svelte.js'
  import { api } from '../lib/api.js'

  let inputValue = $state('')

  $effect(() => {
    if (store.modal) {
      inputValue = ''
    }
  })

  function handleAction(action) {
    if (action === 'close') {
      closeModal()
    } else if (action === 'createNewFile') {
      const path = inputValue.trim()
      if (!path) return
      const fullPath = path.startsWith('/') ? path : '/' + path
      saveFile(fullPath, '')
      closeModal()
      openFile(fullPath)
    } else if (action === 'createNewFolder') {
      const path = inputValue.trim()
      if (!path) return
      const fullPath = path.startsWith('/') ? path : '/' + path
      api.post('/fs/mkdir', { path: fullPath })
      closeModal()
    }
  }
</script>

{#if store.modal}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <div class="modal-overlay" onclick={closeModal} role="dialog"></div>
  <div class="modal-box">
    <div class="modal-header">
      <h3>{store.modal.title}</h3>
      <button class="modal-close" onclick={closeModal}>✕</button>
    </div>
    <div class="modal-body">
      <input
        bind:value={inputValue}
        class="modal-input-field"
        placeholder=""
        autofocus
        onkeydown={(e) => {
          if (e.key === 'Enter') {
            const btn = store.modal?.buttons?.find(b => b.primary)
            if (btn) handleAction(btn.action)
          }
          if (e.key === 'Escape') closeModal()
        }}
      />
    </div>
    <div class="modal-footer">
      {#each store.modal.buttons as btn}
        <button
          class="modal-btn"
          class:primary={btn.primary}
          onclick={() => handleAction(btn.action)}>
          {btn.text}
        </button>
      {/each}
    </div>
  </div>
{/if}

<style>
  .modal-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0,0,0,0.3);
    backdrop-filter: blur(4px);
    z-index: 100;
  }
  .modal-box {
    position: fixed;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    background: var(--theme-card);
    border: 1px solid var(--theme-border);
    border-radius: 12px;
    min-width: 420px;
    max-width: 90vw;
    color: var(--theme-bg-f);
    z-index: 101;
    box-shadow: 0 8px 30px rgba(0,0,0,0.12);
  }
  :global(.dark) .modal-box {
    box-shadow: 0 8px 30px rgba(0,0,0,0.6);
  }
  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px 20px;
    border-bottom: 1px solid var(--theme-border);
  }
  .modal-header h3 {
    font-size: 14px;
    font-weight: 600;
    margin: 0;
  }
  .modal-close {
    background: transparent;
    border: none;
    color: var(--theme-muted);
    cursor: pointer;
    font-size: 16px;
    padding: 4px 8px;
    border-radius: 4px;
  }
  .modal-close:hover {
    background: var(--theme-accent);
    color: var(--theme-bg-f);
  }
  .modal-body {
    padding: 20px;
  }
  .modal-input-field {
    width: 100%;
    padding: 10px 14px;
    border: 1px solid var(--theme-border);
    background: var(--theme-bg);
    color: var(--theme-bg-f);
    font-size: 14px;
    outline: none;
    border-radius: 8px;
    transition: border-color 0.15s;
  }
  .modal-input-field:focus {
    border-color: var(--theme-focus);
    box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.15);
  }
  .modal-footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    padding: 16px 20px;
    border-top: 1px solid var(--theme-border);
  }
  .modal-btn {
    padding: 8px 18px;
    border: 1px solid var(--theme-border);
    background: var(--theme-bg);
    color: var(--theme-bg-f);
    cursor: pointer;
    font-size: 13px;
    border-radius: 8px;
    font-weight: 500;
    transition: all 0.15s;
  }
  .modal-btn:hover {
    background: var(--theme-accent);
  }
  .modal-btn.primary {
    background: var(--theme-primary);
    border-color: var(--theme-primary);
    color: var(--theme-primary-f);
  }
  .modal-btn.primary:hover {
    opacity: 0.9;
  }
</style>
