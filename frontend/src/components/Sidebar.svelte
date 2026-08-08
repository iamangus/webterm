<script>
  import FileTree from './FileTree.svelte'
  import GitPanel from './GitPanel.svelte'
  import SidebarTerminal from './SidebarTerminal.svelte'
  import OpenCodePanel from './OpenCodePanel.svelte'
  import { store } from '../lib/stores.svelte.js'
</script>

<div class="sidebar" style="width: {store.sidebarWidth}px">
  {#if store.activePanel === 'explorer'}
    <FileTree />
  {:else if store.activePanel === 'git'}
    <GitPanel />
  {:else if store.activePanel === 'terminal'}
    <SidebarTerminal />
  {:else if store.activePanel === 'opencode'}
    <OpenCodePanel />
  {/if}
</div>

<style>
  .sidebar {
    width: var(--sidebar-width);
    min-width: 180px;
    max-width: 500px;
    background: var(--theme-card);
    border-right: 1px solid var(--theme-border);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }
</style>
