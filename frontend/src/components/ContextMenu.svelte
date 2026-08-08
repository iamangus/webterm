<script>
  import { store, closeCtxMenu } from '../lib/stores.svelte.js'

  $effect(() => {
    if (store.ctxMenu) {
      const handler = () => closeCtxMenu()
      setTimeout(() => document.addEventListener('click', handler, { once: true }), 0)
      return () => document.removeEventListener('click', handler)
    }
  })
</script>

{#if store.ctxMenu}
  <div
    class="context-menu"
    style="left: {store.ctxMenu.x}px; top: {store.ctxMenu.y}px">
    {#each store.ctxMenu.items as item}
      {#if item.sep}
        <div class="ctx-sep"></div>
      {:else}
        <div class="ctx-item" onclick={() => { closeCtxMenu(); item.action() }}>
          {item.label}
        </div>
      {/if}
    {/each}
  </div>
{/if}

<style>
  .context-menu {
    position: fixed;
    background: var(--theme-card);
    border: 1px solid var(--theme-border);
    border-radius: 8px;
    padding: 6px;
    min-width: 180px;
    z-index: 200;
    box-shadow: 0 4px 20px rgba(0,0,0,0.08);
    color: var(--theme-bg-f);
    font-size: 13px;
  }

  :global(.dark) .context-menu {
    box-shadow: 0 4px 20px rgba(0,0,0,0.5);
  }

  .ctx-item {
    padding: 8px 12px;
    cursor: pointer;
    border-radius: 6px;
    transition: background 0.1s;
  }

  .ctx-item:hover {
    background: var(--theme-accent);
  }

  .ctx-sep {
    height: 1px;
    background: var(--theme-border);
    margin: 6px 0;
  }
</style>
