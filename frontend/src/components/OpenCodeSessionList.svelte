<script>
  import { opencode } from '../lib/opencode-api.js'
  import { store } from '../lib/stores.svelte.js'

  let loading = $state(false)

  async function loadSessions() {
    if (!store.ocStatus.configured) return
    loading = true
    try {
      store.ocSessions = (await opencode.session.list()).sort((a, b) => (b.time?.updated ?? 0) - (a.time?.updated ?? 0))
    } catch {}
    loading = false
  }

  async function createSession() {
    try {
      await opencode.session.create({ title: '' })
      await loadSessions()
    } catch {}
  }

  async function deleteSession(id) {
    try {
      await opencode.session.delete(id)
      if (store.ocActiveSession?.id === id) {
        store.ocActiveSession = null
        store.ocMessages = []
      }
      await loadSessions()
    } catch {}
  }

  function selectSession(session) {
    store.ocActiveSession = session
    store.ocMessages = []
  }

  $effect(() => {
    loadSessions()
  })
</script>

<div class="oc-sessions">
  <div class="oc-sessions-header">
    <span>Sessions</span>
    <button class="oc-btn oc-btn-sm" onclick={createSession}>+ New</button>
  </div>

  <div class="oc-sessions-list">
    {#if loading}
      <div class="oc-empty">Loading...</div>
    {:else if store.ocSessions.length === 0}
      <div class="oc-empty">No sessions yet</div>
    {:else}
      {#each store.ocSessions as session}
        <div class="oc-session-item" class:active={store.ocActiveSession?.id === session.id} onclick={() => selectSession(session)}>
          <div class="oc-session-info">
            <div class="oc-session-title">{session.title || 'Untitled'}</div>
            {#if session.time?.created}
              <div class="oc-session-time">{new Date(session.time.created).toLocaleString()}</div>
            {/if}

          </div>
          <button class="oc-session-delete" onclick={(e) => { e.stopPropagation(); deleteSession(session.id) }} title="Delete session">×</button>
        </div>
      {/each}
    {/if}
  </div>
</div>

<style>
  .oc-sessions { display: flex; flex-direction: column; flex: 1; overflow: hidden; }
  .oc-sessions-header { display: flex; align-items: center; justify-content: space-between; padding: 10px 14px; font-size: 11px; font-weight: 600; text-transform: uppercase; letter-spacing: 0.5px; color: var(--theme-muted); border-bottom: 1px solid var(--theme-border); }
  .oc-sessions-list { flex: 1; overflow-y: auto; padding: 8px; }
  .oc-empty { color: var(--theme-muted); padding: 16px 8px; font-size: 12px; text-align: center; }
  .oc-session-item { display: flex; align-items: center; justify-content: space-between; padding: 8px 10px; border-radius: 6px; cursor: pointer; transition: background 0.1s; margin-bottom: 2px; }
  .oc-session-item:hover { background: var(--theme-accent); }
  .oc-session-item.active { background: rgba(37, 99, 235, 0.08); outline: 1px solid rgba(37, 99, 235, 0.2); }
  :global(.dark) .oc-session-item.active { background: rgba(96, 165, 250, 0.1); outline: 1px solid rgba(96, 165, 250, 0.2); }
  .oc-session-info { flex: 1; min-width: 0; }
  .oc-session-title { font-size: 13px; font-weight: 500; color: var(--theme-bg-f); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .oc-session-time { font-size: 11px; color: var(--theme-muted); margin-top: 2px; }
  .oc-session-delete { background: transparent; border: none; color: var(--theme-muted); cursor: pointer; padding: 4px 6px; border-radius: 4px; font-size: 14px; opacity: 0; transition: all 0.1s; }
  .oc-session-item:hover .oc-session-delete { opacity: 1; }
  .oc-session-delete:hover { background: rgba(239, 68, 68, 0.1); color: #ef4444; }
  .oc-btn { padding: 4px 10px; border: 1px solid var(--theme-border); border-radius: 4px; background: var(--theme-card); color: var(--theme-bg-f); font-size: 11px; font-family: inherit; cursor: pointer; transition: all 0.15s; }
  .oc-btn:hover:not(:disabled) { background: var(--theme-accent); }
</style>
