<script>
  import { store } from '../lib/stores.svelte.js'
</script>

<div class="statusbar-wrapper">
  <div class="statusbar">
    <div class="status-left">
      {#if store.branch}
        <span
          class="status-item"
          onclick={() => store.activePanel = 'git'}
          onmouseenter={(e) => e.currentTarget.style.background = 'var(--theme-accent)'}
          onmouseleave={(e) => e.currentTarget.style.background = 'transparent'}>
          <span style="font-size: 10px">⎇</span> {store.branch}
        </span>
      {/if}
    </div>
    <div class="status-right">
      <span class="status-item muted" id="status-position"></span>
      <span class="status-item muted">UTF-8</span>
      <span class="status-item muted">LF</span>
      <span class="status-item muted" id="status-language"></span>
    </div>
  </div>
</div>

<style>
  .statusbar-wrapper {
    min-height: var(--statusbar-height);
  }

  .statusbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    background: var(--theme-card);
    color: var(--theme-bg-f);
    border-top: 1px solid var(--theme-border);
    padding: 0 12px;
    min-height: var(--statusbar-height);
    font-size: 12px;
    z-index: 10;
  }

  .status-left, .status-right {
    display: flex;
    align-items: center;
    gap: 14px;
  }

  .status-item {
    padding: 2px 6px;
    border-radius: 4px;
    cursor: pointer;
    transition: background 0.1s;
    white-space: nowrap;
  }

  .status-item.muted {
    color: var(--theme-muted);
    cursor: default;
    padding: 2px 4px;
  }
</style>
