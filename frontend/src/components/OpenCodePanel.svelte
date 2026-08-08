<script>
  import OpenCodeSessionList from './OpenCodeSessionList.svelte'
</script>

<div class="oc-panel">
  <div class="oc-header">
    <span class="oc-title">Sessions</span>
  </div>

  <div class="oc-body">
    <OpenCodeSessionList />
  </div>
</div>

<style>
  .oc-panel {
    display: flex;
    flex-direction: column;
    height: 100%;
  }
  .oc-header {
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
  .oc-body {
    flex: 1;
    overflow: hidden;
    display: flex;
    flex-direction: column;
  }
</style>
