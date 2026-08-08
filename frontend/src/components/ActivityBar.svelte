<script>
  import { Copy, Terminal, GitBranch, Bot, Moon, Sun } from 'lucide-svelte'
  import { store, toggleTheme } from '../lib/stores.svelte.js'

  function switchPanel(name) {
    if (name === 'terminal') {
      if (store.terminalFullscreen) {
        store.terminalFullscreen = false
        store.activePanel = 'explorer'
        return
      }
      store.terminalFullscreen = true
      store.activePanel = 'terminal'
      return
    }
    store.terminalFullscreen = false
    store.activePanel = name
  }
</script>

<div class="activity-bar">
  <div class="activity-top">
    <button class="activity-btn" class:active={store.activePanel === 'explorer'} onclick={() => switchPanel('explorer')} title="Explorer">
      <Copy size={18} />
    </button>
    <button class="activity-btn" class:active={store.activePanel === 'terminal'} onclick={() => switchPanel('terminal')} title="Terminal">
      <Terminal size={18} />
    </button>
    <button class="activity-btn" class:active={store.activePanel === 'git'} onclick={() => switchPanel('git')} title="Source Control">
      <GitBranch size={18} />
    </button>
    {#if store.ocStatus.configured}
      <button class="activity-btn" class:active={store.activePanel === 'opencode'} onclick={() => switchPanel('opencode')} title="OpenCode">
        <Bot size={18} />
      </button>
    {/if}
  </div>
  <div class="activity-bottom">
    <button class="activity-btn" onclick={toggleTheme} title="Toggle Theme">
      {#if store.isDark}
        <Sun size={18} />
      {:else}
        <Moon size={18} />
      {/if}
    </button>
  </div>
</div>

<style>
  .activity-bar {
    width: var(--activity-bar-width);
    min-width: var(--activity-bar-width);
    background: var(--theme-card-dark);
    border-right: 1px solid var(--theme-border);
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    align-items: center;
    padding: 12px 0;
    z-index: 20;
  }
  .activity-top, .activity-bottom {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
  }
  .activity-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    border-radius: 10px;
    color: var(--theme-muted);
    background: transparent;
    border: none;
    cursor: pointer;
    transition: color 0.15s, background 0.15s, transform 0.1s;
    position: relative;
  }
  .activity-btn:hover {
    color: var(--theme-bg-f);
    background: var(--theme-accent);
  }
  .activity-btn.active {
    color: var(--theme-primary);
    background: rgba(37, 99, 235, 0.1);
  }
  :global(.dark) .activity-btn.active {
    background: rgba(96, 165, 250, 0.12);
  }
</style>
