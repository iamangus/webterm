<script>
  import { opencode } from '../lib/opencode-api.js'

  let { part, sessionID, messageParts, diffs, cwd } = $props()

  function onVisible(node, callback) {
    if (typeof IntersectionObserver === 'undefined') {
      callback?.()
      return { destroy() {} }
    }
    const observer = new IntersectionObserver((entries) => {
      if (entries.some(e => e.isIntersecting)) {
        callback?.()
        observer.disconnect()
      }
    }, { rootMargin: '200px' })
    observer.observe(node)
    return { destroy() { observer.disconnect() } }
  }

  const FILE_ICONS = {
    js: '📜', mjs: '📜', cjs: '📜', jsx: '📜',
    ts: '📘', tsx: '📘', mts: '📘', cts: '📘',
    py: '🐍', pyi: '🐍', pyc: '🐍',
    rs: '🦀',
    go: '🐹',
    rb: '💎', gemspec: '💎',
    php: '🐘',
    java: '☕', kt: '🟣', scala: '🔴', swift: '🟠',
    c: '🔵', h: '🔵', cpp: '🔵', cxx: '🔵', cc: '🔵', hpp: '🔵',
    cs: '🟢', fs: '🟢', vb: '🟢',
    sh: '🐚', bash: '🐚', zsh: '🐚', fish: '🐚',
    ps1: '💙', bat: '💙', cmd: '💙',
    html: '🌐', htm: '🌐', xhtml: '🌐',
    vue: '💚', svelte: '🟠', astro: '🚀',
    css: '🎨', scss: '🎨', sass: '🎨', less: '🎨', stylus: '🎨',
    json: '📋', jsonc: '📋', json5: '📋',
    yaml: '📋', yml: '📋', toml: '📋', ini: '📋', conf: '📋', cfg: '📋',
    xml: '📋', env: '🔒',
    md: '📝', mdx: '📝', markdown: '📝', rst: '📝', txt: '📝',
    tex: '📚', rmd: '📚',
    sql: '🗄️', ddl: '🗄️',
    png: '🖼️', jpg: '🖼️', jpeg: '🖼️', gif: '🖼️', svg: '🖼️', webp: '🖼️', ico: '🖼️', bmp: '🖼️',
    pdf: '📕', doc: '📕', docx: '📕', odt: '📕',
    xls: '📗', xlsx: '📗', csv: '📗', ods: '📗',
    ppt: '📙', pptx: '📙', odp: '📙',
    zip: '📦', tar: '📦', gz: '📦', bz2: '📦', xz: '📦', '7z': '📦', rar: '📦',
    lock: '🔒', lockb: '🔒',
    log: '📜',
  }

  function fileExt(name) {
    if (!name) return ''
    const m = String(name).match(/\.([^./\\]+)$/)
    return m ? m[1].toLowerCase() : ''
  }

  function fileTypeIcon(name) {
    if (!name) return '📄'
    const ext = fileExt(name)
    if (ext && FILE_ICONS[ext]) return FILE_ICONS[ext]
    const base = String(name).split(/[/\\]/).pop().toLowerCase()
    if (FILE_ICONS[base]) return FILE_ICONS[base]
    if (base === 'dockerfile') return '🐳'
    if (base === 'makefile') return '🔧'
    if (base === 'gemfile' || base === 'rakefile') return '💎'
    if (base.startsWith('.')) return '⚙️'
    return '📄'
  }

  function partKey() {
    return part.id || part.messageID || Math.random().toString(36).slice(2)
  }

  function patchKey() {
    return partKey()
  }

  function shortenPath(p, base) {
    if (!p || !base) return p || ''
    const cleaned = base.replace(/\/$/, '')
    if (p.startsWith(cleaned + '/')) return p.slice(cleaned.length + 1)
    if (p.startsWith(cleaned)) return p.slice(cleaned.length).replace(/^\/+/, '')
    return p
  }

  function aggregateFromToolParts() {
    if (!messageParts || !Array.isArray(messageParts)) return []
    const out = []
    for (const tp of messageParts) {
      if (tp.type !== 'tool') continue
      const st = tp.state || {}
      const md = st.metadata || {}
      const diffText = md.diff
      if (diffText) {
        const file = st.input?.filePath || st.input?.file_path || st.input?.path || st.input?.notebook_path || ''
        let adds = 0, dels = 0
        for (const line of diffText.split('\n')) {
          if (line.startsWith('+') && !line.startsWith('+++')) adds++
          else if (line.startsWith('-') && !line.startsWith('---')) dels++
        }
        out.push({
          file,
          patch: diffText,
          additions: adds || md.additions || 0,
          deletions: dels || md.deletions || 0,
          status: !adds && dels ? 'deleted' : !dels && adds ? 'added' : 'modified',
        })
      }
    }
    return out
  }

  function parseUnifiedDiff(text) {
    if (!text) return []
    const hunks = []
    const lines = text.split('\n')
    let current = null
    for (const line of lines) {
      if (line.startsWith('@@')) {
        const m = line.match(/^@@\s*-?\d+(?:,\d+)?\s*\+\d+(?:,\d+)?\s*@@(.*)$/)
        current = { header: m ? m[1].trim() : '', lines: [] }
        hunks.push(current)
      } else if (current) {
        if (line.startsWith('+') || line.startsWith('-') || line.startsWith(' ')) {
          current.lines.push(line)
        }
      }
    }
    return hunks
  }

  function totalStats(files) {
    let adds = 0, dels = 0
    for (const f of files || []) {
      adds += f.additions || 0
      dels += f.deletions || 0
    }
    return { adds, dels }
  }

  let fileExpanded = $state({})
  function toggleFile(idx) {
    fileExpanded = { ...fileExpanded, [idx]: !fileExpanded[idx] }
  }

  let diffData = $state(null)
  let diffLoading = $state(false)
  let diffError = $state(null)
  const diffCache = new Map()

  async function loadDiff() {
    if (diffLoading || diffData) return
    if (Array.isArray(diffs)) {
      diffData = diffs
      return
    }
    if (!sessionID || !part.messageID) {
      diffData = aggregateFromToolParts()
      return
    }
    const key = sessionID + ':' + part.messageID
    if (diffCache.has(key)) {
      diffData = diffCache.get(key)
      return
    }
    diffLoading = true
    try {
      const data = await opencode.session.diff(sessionID, 'messageID=' + part.messageID)
      let list = Array.isArray(data) ? data : []
      if (list.length === 0) list = aggregateFromToolParts()
      diffCache.set(key, list)
      diffData = list
    } catch (e) {
      diffError = String(e)
      diffData = aggregateFromToolParts()
    } finally {
      diffLoading = false
    }
  }
</script>

<div class="oc-patch-diff-block" use:onVisible={loadDiff}>
  {#if diffLoading}
    <div class="oc-patch-loading">Loading diff...</div>
  {:else if diffError}
    <div class="oc-patch-error">{diffError}</div>
  {:else if !diffData}
    <div class="oc-patch-loading">Loading diff...</div>
  {:else if diffData.length === 0}
    <div class="oc-patch-empty">No changes for this patch</div>
  {:else}
    {#each diffData as f, i (f.file + i)}
      {@const fileKey = patchKey() + ':' + f.file + ':' + i}
      {@const fileOpen = fileExpanded[fileKey] ?? true}
      <div class="oc-patch-file" data-status={f.status || 'modified'}>
        <div class="oc-patch-file-header" onclick={() => toggleFile(fileKey)} role="button" tabindex="0"
             onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); toggleFile(fileKey) } }}>
          <span class="oc-patch-file-toggle">{fileOpen ? '▾' : '▸'}</span>
          <span class="oc-patch-file-icon">{fileTypeIcon(f.file)}</span>
          <span class="oc-patch-file-status" data-status={f.status || 'modified'}>
            {f.status === 'added' ? '+' : f.status === 'deleted' ? '−' : '~'}
          </span>
          <span class="oc-patch-file-name" title={f.file}>{shortenPath(f.file, cwd)}</span>
          <span class="oc-patch-file-stats">
            <span class="oc-patch-add">+{f.additions || 0}</span>
            <span class="oc-patch-del">-{f.deletions || 0}</span>
          </span>
        </div>
        {#if fileOpen}
          {#if f.patch}
            <div class="oc-patch-diff">
              {#each parseUnifiedDiff(f.patch) as hunk}
                <div class="oc-patch-hunk-header">@@{hunk.header ? ' ' + hunk.header : ''} @@</div>
                {#each hunk.lines || [] as line}
                  <div class="oc-patch-line {line.startsWith('+') ? 'add' : line.startsWith('-') ? 'del' : 'ctx'}">
                    <span class="oc-patch-marker">{line.startsWith('+') ? '+' : line.startsWith('-') ? '-' : ' '}</span>
                    <span class="oc-patch-content">{line.slice(1)}</span>
                  </div>
                {/each}
              {/each}
            </div>
          {:else}
            <div class="oc-patch-no-content">No diff content</div>
          {/if}
        {/if}
      </div>
    {/each}
  {/if}
</div>

<style>
  .oc-patch-diff-block {
    margin: 6px 0 0 0;
  }
  .oc-patch-loading, .oc-patch-empty, .oc-patch-no-content {
    padding: 8px 12px;
    font-size: 14px;
    color: var(--theme-muted);
    font-style: italic;
  }
  .oc-patch-error {
    padding: 8px 12px;
    font-size: 14px;
    color: #ef4444;
  }
  .oc-patch-file {
    border-top: 1px solid var(--theme-border);
  }
  .oc-patch-file-header {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 5px 10px;
    font-size: 14px;
    cursor: pointer;
    user-select: none;
  }
  .oc-patch-file-header:hover { background: var(--theme-accent); }
  .oc-patch-file-toggle {
    font-size: 14px;
    color: var(--theme-muted);
    width: 12px;
    flex-shrink: 0;
  }
  .oc-patch-file-icon {
    font-size: 14px;
    flex-shrink: 0;
  }
  .oc-patch-file-status {
    width: 14px;
    text-align: center;
    font-weight: 600;
    font-size: 14px;
    flex-shrink: 0;
  }
  .oc-patch-file-status[data-status="added"] { color: #3fb950; }
  .oc-patch-file-status[data-status="deleted"] { color: #f85149; }
  .oc-patch-file-status[data-status="modified"] { color: #d29922; }
  .oc-patch-file-name {
    flex: 1;
    color: var(--theme-bg-f);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    min-width: 0;
  }
  .oc-patch-file-stats {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 14px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    flex-shrink: 0;
  }
  .oc-patch-add { color: #3fb950; }
  .oc-patch-del { color: #f85149; }
  .oc-patch-diff {
    font-family: 'Menlo, Monaco, Consolas, monospace';
    font-size: 14px;
    line-height: 1.5;
    overflow-x: auto;
    max-height: 500px;
    overflow-y: auto;
    background: #0d1117;
    border-top: 1px solid var(--theme-border);
  }
  .oc-patch-hunk-header {
    background: rgba(110, 118, 129, 0.15);
    color: #8b949e;
    padding: 2px 12px;
    font-size: 14px;
  }
  .oc-patch-line {
    display: flex;
    align-items: flex-start;
    padding: 0 12px;
    white-space: pre;
  }
  .oc-patch-line.add { background: rgba(63, 185, 80, 0.12); color: #7ee787; }
  .oc-patch-line.del { background: rgba(248, 81, 73, 0.12); color: #ffa198; }
  .oc-patch-line.ctx { color: #c9d1d9; }
  .oc-patch-marker {
    width: 14px;
    flex-shrink: 0;
    color: #6e7681;
    user-select: none;
  }
  .oc-patch-content { flex: 1; }
</style>
