<script>
  import { marked } from 'marked'
  import hljs from 'highlight.js/lib/core'
  import javascript from 'highlight.js/lib/languages/javascript'
  import typescript from 'highlight.js/lib/languages/typescript'
  import bash from 'highlight.js/lib/languages/bash'
  import json from 'highlight.js/lib/languages/json'
  import xml from 'highlight.js/lib/languages/xml'
  import css from 'highlight.js/lib/languages/css'
  import python from 'highlight.js/lib/languages/python'
  import go from 'highlight.js/lib/languages/go'
  import rust from 'highlight.js/lib/languages/rust'
  import yaml from 'highlight.js/lib/languages/yaml'
  import markdown from 'highlight.js/lib/languages/markdown'
  import sql from 'highlight.js/lib/languages/sql'
  import 'highlight.js/styles/github-dark.css'

  hljs.registerLanguage('javascript', javascript)
  hljs.registerLanguage('js', javascript)
  hljs.registerLanguage('typescript', typescript)
  hljs.registerLanguage('ts', typescript)
  hljs.registerLanguage('tsx', typescript)
  hljs.registerLanguage('jsx', javascript)
  hljs.registerLanguage('bash', bash)
  hljs.registerLanguage('sh', bash)
  hljs.registerLanguage('shell', bash)
  hljs.registerLanguage('json', json)
  hljs.registerLanguage('html', xml)
  hljs.registerLanguage('xml', xml)
  hljs.registerLanguage('css', css)
  hljs.registerLanguage('python', python)
  hljs.registerLanguage('py', python)
  hljs.registerLanguage('go', go)
  hljs.registerLanguage('rust', rust)
  hljs.registerLanguage('rs', rust)
  hljs.registerLanguage('yaml', yaml)
  hljs.registerLanguage('yml', yaml)
  hljs.registerLanguage('markdown', markdown)
  hljs.registerLanguage('md', markdown)
  hljs.registerLanguage('sql', sql)

  marked.setOptions({
    breaks: true,
    gfm: true
  })

  const renderer = new marked.Renderer()
  renderer.code = (code, lang) => {
    const text = typeof code === 'string' ? code : (code.text || '')
    const language = typeof code === 'string' ? lang : (code.lang || '')
    let highlighted
    try {
      if (language && hljs.getLanguage(language)) {
        highlighted = hljs.highlight(text, { language }).value
      } else {
        highlighted = hljs.highlightAuto(text).value
      }
    } catch {
      highlighted = escapeHtml(text)
    }
    return `<pre class="hljs"><code class="hljs language-${escapeHtml(language || '')}">${highlighted}</code></pre>`
  }
  marked.use({ renderer })

  import PatchDiff from './PatchDiff.svelte'
  import Icon from './Icon.svelte'

  let { part, messageMeta, sessionID, messageParts, cwd } = $props()

  function escapeHtml(s) {
    return String(s).replace(/[&<>"']/g, c => ({ '&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;' }[c]))
  }

  function renderMarkdown(text) {
    if (!text) return ''
    try {
      return marked.parse(text)
    } catch {
      return escapeHtml(text)
    }
  }

  function formatJSON(obj) {
    try {
      return JSON.stringify(obj, null, 2)
    } catch {
      return String(obj)
    }
  }

  function toolIcon(tool) {
    const t = (tool || '').toLowerCase()
    if (t.includes('bash') || t.includes('shell') || t === 'sh' || t === 'command') return 'terminal'
    if (t.includes('read')) return 'file-text'
    if (t.includes('write') || t.includes('edit')) return 'pencil'
    if (t.includes('glob') || t.includes('find')) return 'search'
    if (t.includes('grep') || t.includes('search')) return 'search'
    if (t.includes('web') || t.includes('fetch') || t.includes('http')) return 'globe'
    if (t.includes('task') || t.includes('agent')) return 'bot'
    if (t.includes('patch') || t.includes('diff')) return 'git-pull-request'
    return 'wrench'
  }

  function toolDisplayName(tool) {
    const t = (tool || '').toLowerCase()
    if (t.includes('bash') || t.includes('shell') || t === 'sh' || t === 'command') return 'Shell Command'
    if (t.includes('read')) return 'Read File'
    if (t.includes('write') || t.includes('edit')) return 'Edit File'
    if (t.includes('glob') || t.includes('find') || t.includes('grep') || t.includes('search')) return 'Search Files'
    if (t.includes('web') || t.includes('fetch') || t.includes('http')) return 'Fetch URL'
    if (t.includes('task') || t.includes('agent')) return 'Run Agent'
    return tool || 'Tool'
  }

  function shortenPath(p, base) {
    if (!p || !base) return p || ''
    const cleaned = base.replace(/\/$/, '')
    if (p.startsWith(cleaned + '/')) return p.slice(cleaned.length + 1)
    if (p.startsWith(cleaned)) return p.slice(cleaned.length).replace(/^\/+/, '')
    return p
  }

  function fileIconFor(name) {
    if (!name) return 'file'
    const ext = (String(name).match(/\.([^./\\]+)$/)?.[1] || '').toLowerCase()
    const base = String(name).split(/[/\\]/).pop().toLowerCase()
    if (base === 'dockerfile' || base === 'makefile') return 'file-cog'
    if (ext === 'go' || ext === 'py' || ext === 'rs' || ext === 'rb' ||
        ext === 'js' || ext === 'ts' || ext === 'jsx' || ext === 'tsx' ||
        ext === 'mjs' || ext === 'cjs' || ext === 'mts' || ext === 'cts' ||
        ext === 'java' || ext === 'kt' || ext === 'scala' || ext === 'swift' ||
        ext === 'c' || ext === 'h' || ext === 'cpp' || ext === 'cxx' || ext === 'cc' || ext === 'hpp' ||
        ext === 'cs' || ext === 'fs' || ext === 'vb' || ext === 'php' ||
        ext === 'svelte' || ext === 'vue' || ext === 'astro' ||
        ext === 'css' || ext === 'scss' || ext === 'sass' || ext === 'less' || ext === 'stylus' ||
        ext === 'html' || ext === 'htm' || ext === 'xhtml' || ext === 'xml' ||
        ext === 'sql') return 'file-code'
    if (ext === 'json' || ext === 'jsonc' || ext === 'json5') return 'file-json'
    if (ext === 'png' || ext === 'jpg' || ext === 'jpeg' || ext === 'gif' ||
        ext === 'svg' || ext === 'webp' || ext === 'ico' || ext === 'bmp') return 'file-image'
    if (ext === 'mp4' || ext === 'mov' || ext === 'webm' || ext === 'mkv') return 'file-video'
    if (ext === 'mp3' || ext === 'wav' || ext === 'ogg' || ext === 'flac') return 'file-music'
    if (ext === 'zip' || ext === 'tar' || ext === 'gz' || ext === 'bz2' ||
        ext === 'xz' || ext === '7z' || ext === 'rar') return 'file-archive'
    if (ext === 'sh' || ext === 'bash' || ext === 'zsh' || ext === 'fish' ||
        ext === 'ps1' || ext === 'bat' || ext === 'cmd') return 'file-terminal'
    if (ext === 'lock' || ext === 'lockb' || ext === 'env') return 'file-lock'
    if (ext === 'md' || ext === 'mdx' || ext === 'markdown' || ext === 'rst' || ext === 'txt' ||
        ext === 'log' || ext === 'tex' || ext === 'rmd' || ext === 'yaml' || ext === 'yml' ||
        ext === 'toml' || ext === 'ini' || ext === 'conf' || ext === 'cfg') return 'file-text'
    return 'file'
  }

  function toolFileName(tool, state) {
    const input = state?.input
    if (input && typeof input === 'object') {
      const raw = input.file_path || input.path || input.filePath || input.notebook_path || ''
      return raw ? shortenPath(raw, cwd) : ''
    }
    if (state?.title) return state.title
    return ''
  }

  function toolEditStats(state) {
    const md = state?.metadata
    if (!md) return null
    const fd = md.filediff
    if (fd && (typeof fd.additions === 'number' || typeof fd.deletions === 'number')) {
      return { adds: fd.additions || 0, dels: fd.deletions || 0 }
    }
    const adds = md.additions ?? md.adds ?? md.linesAdded
    const dels = md.deletions ?? md.dels ?? md.linesRemoved
    if (typeof adds === 'number' || typeof dels === 'number') {
      return { adds: adds || 0, dels: dels || 0 }
    }
    return null
  }

  function toolDiffs(state) {
    const diffText = state?.metadata?.diff
    if (!diffText) return []
    const file = toolFileName('', state) || ''
    let adds = 0, dels = 0
    for (const line of diffText.split('\n')) {
      if (line.startsWith('+') && !line.startsWith('+++')) adds++
      else if (line.startsWith('-') && !line.startsWith('---')) dels++
    }
    return [{
      file,
      patch: diffText,
      additions: adds,
      deletions: dels,
      status: !adds && dels ? 'deleted' : !dels && adds ? 'added' : 'modified',
    }]
  }

  function toolStatusClass(state) {
    return state?.status || ''
  }

  function formatDuration(start, end) {
    if (!start || !end) return ''
    const ms = new Date(end) - new Date(start)
    if (ms < 1000) return Math.round(ms) + 'ms'
    return (ms / 1000).toFixed(1) + 's'
  }

  let toolExpanded = $state({})
  function toggleTool(idx) {
    toolExpanded = { ...toolExpanded, [idx]: !toolExpanded[idx] }
  }

  let reasoningExpanded = $state({})
  function toggleReasoning(key) {
    reasoningExpanded = { ...reasoningExpanded, [key]: !reasoningExpanded[key] }
  }

  function partKey() {
    return part.id || part.messageID || Math.random().toString(36).slice(2)
  }

  function isPatchAttachedToTool() {
    if (!messageParts || part.type !== 'patch') return false
    const idx = messageParts.indexOf(part)
    if (idx <= 0) return false
    return messageParts.slice(0, idx).some(p => p?.type === 'tool' && toolDiffs(p.state || {}).length)
  }
</script>

{#if part.type !== 'step-start' && part.type !== 'step-finish'}
<div class="oc-message">
  {#if part.type === 'text'}
    {#if part.role === 'user'}
      <div class="oc-msg-text">{part.text}</div>
    {:else}
      <div class="oc-msg-md">{@html renderMarkdown(part.text)}</div>
    {/if}

  {:else if part.type === 'reasoning'}
    {@const rPreview = ((part.text || '').trim().split('\n').find(l => l.trim()) || '').slice(0, 80).trim()}
    {@const rKey = partKey()}
    <div class="oc-reasoning-row">
      <button class="oc-reasoning-trigger" onclick={() => toggleReasoning(rKey)}>
        <span class="oc-reasoning-preview">{rPreview || 'Reasoning'}{rPreview.length === 80 ? '…' : ''}</span>
        <span class="oc-reasoning-toggle">{reasoningExpanded[rKey] ? '▾' : '▸'}</span>
      </button>
      {#if reasoningExpanded[rKey]}
        <div class="oc-reasoning-body">{@html renderMarkdown(part.text || '')}</div>
      {/if}
    </div>

  {:else if part.type === 'tool'}
    {@const state = part.state || {}}
    {@const status = state.status || 'pending'}
    {@const expanded = toolExpanded[partKey()]}
    {@const fileName = toolFileName(part.tool, state)}
    {@const editStats = toolEditStats(state)}
    {@const isCmd = !fileName && (state.input?.command || state.input?.url)}
    {@const diffs = toolDiffs(state)}
    <div class="oc-tool" data-status={status}>
      <div class="oc-tool-row" onclick={() => toggleTool(partKey())} onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); toggleTool(partKey()) } }} role="button" tabindex="0">
        <span class="oc-tool-icon"><Icon name={toolIcon(part.tool)} /></span>
        <span class="oc-tool-name">{toolDisplayName(part.tool)}</span>
        {#if fileName}
          <span class="oc-tool-file-icon"><Icon name={fileIconFor(fileName)} /></span>
          <span class="oc-tool-file-name" title={fileName}>{fileName}</span>
        {/if}
        {#if isCmd && state.input?.command}
          {#if state.startTime && state.endTime}
            <span class="oc-tool-duration">{formatDuration(state.startTime, state.endTime)}</span>
          {/if}
          <code class="oc-tool-cmd">{state.input.command}</code>
        {/if}
        {#if isCmd && state.input?.url}
          <a class="oc-tool-cmd" href={state.input.url} target="_blank" rel="noopener">{state.input.url}</a>
        {/if}
        {#if editStats}
          <span class="oc-tool-stats">
            <span class="oc-tool-add">+{editStats.adds}</span>
            <span class="oc-tool-del">-{editStats.dels}</span>
          </span>
        {/if}
      </div>
      {#if expanded}
        <div class="oc-tool-body">
          {#if state.status === 'running' || state.status === 'pending'}
            <div class="oc-tool-running">Running...</div>
          {/if}
          {#if state.output && !diffs.length}
            <pre class="oc-tool-output">{state.output}</pre>
          {/if}
          {#if state.error}
            <pre class="oc-tool-error">{state.error}</pre>
          {/if}
          {#if state.input && !state.input.command && !state.input.url && !state.input.file_path && !state.input.filePath && !state.input.path}
            <details class="oc-tool-details">
              <summary>Input</summary>
              <pre>{formatJSON(state.input)}</pre>
            </details>
          {/if}
          {#if diffs.length}
            <PatchDiff {part} {sessionID} {messageParts} {diffs} {cwd} />
          {/if}
        </div>
      {/if}
    </div>

  {:else if part.type === 'file'}
    <div class="oc-file">
      <span class="oc-file-icon"><Icon name="paperclip" /></span>
      <span class="oc-file-label">{part.filename || part.url}</span>
    </div>

  {:else if part.type === 'compaction'}
    <div class="oc-step">Compaction</div>

  {:else if part.type === 'step-start' || part.type === 'step-finish'}
    <!-- Hidden: step boundaries add noise in the chat transcript. -->

  {:else if part.type === 'agent'}
    <div class="oc-agent-card">
      <span class="oc-agent-icon"><Icon name="bot" /></span>
      <span class="oc-agent-name">Agent: {part.name}</span>
    </div>

  {:else if part.type === 'patch'}
    {#if !isPatchAttachedToTool()}
      <PatchDiff {part} {sessionID} {messageParts} {cwd} />
    {/if}

  {:else}
    <div class="oc-unknown">[{part.type}]</div>
  {/if}
</div>
{/if}

<style>
  .oc-message { font-size: 14px; font-family: inherit; padding: var(--oc-line-gap) 0; }
  .oc-msg-text {
    font-size: 14px;
    line-height: 1.6;
    color: var(--theme-bg-f);
    white-space: pre-wrap;
    word-break: break-word;
  }
  .oc-msg-md {
    font-size: 14px;
    line-height: 1.6;
    color: var(--theme-bg-f);
    word-break: break-word;
  }
  .oc-msg-md :global(p) { margin: 0 0 8px; }
  .oc-msg-md :global(p:last-child) { margin-bottom: 0; }
  .oc-msg-md :global(h1),
  .oc-msg-md :global(h2),
  .oc-msg-md :global(h3),
  .oc-msg-md :global(h4) {
    margin: 12px 0 8px;
    font-weight: 600;
    line-height: 1.3;
  }
  .oc-msg-md :global(h1) { font-size: 14px; }
  .oc-msg-md :global(h2) { font-size: 14px; }
  .oc-msg-md :global(h3) { font-size: 14px; }
  .oc-msg-md :global(h4) { font-size: 14px; }
  .oc-msg-md :global(ul),
  .oc-msg-md :global(ol) {
    margin: 8px 0;
    padding-left: 24px;
  }
  .oc-msg-md :global(li) { margin: 2px 0; }
  .oc-msg-md :global(a) {
    color: var(--theme-primary);
    text-decoration: none;
  }
  .oc-msg-md :global(a:hover) { text-decoration: underline; }
  .oc-msg-md :global(code) {
    font-family: 'Menlo, Monaco, Consolas, monospace';
    font-size: 14px;
    padding: 1px 5px;
    background: var(--theme-card);
    border: 1px solid var(--theme-border);
    border-radius: 3px;
    color: var(--theme-bg-f);
  }
  .oc-msg-md :global(pre) {
    margin: 8px 0;
    background: #0d1117;
    border: 1px solid var(--theme-border);
    border-radius: 6px;
    overflow: hidden;
  }
  .oc-msg-md :global(pre code) {
    display: block;
    padding: 12px 14px;
    background: transparent;
    border: none;
    border-radius: 0;
    font-size: 14px;
    line-height: 1.5;
    overflow-x: auto;
    white-space: pre;
  }
  .oc-msg-md :global(blockquote) {
    margin: 8px 0;
    padding: 4px 12px;
    border-left: 3px solid var(--theme-border);
    color: var(--theme-muted);
  }
  .oc-msg-md :global(hr) {
    border: none;
    border-top: 1px solid var(--theme-border);
    margin: 12px 0;
  }
  .oc-msg-md :global(table) {
    border-collapse: collapse;
    margin: 8px 0;
  }
  .oc-msg-md :global(th),
  .oc-msg-md :global(td) {
    border: 1px solid var(--theme-border);
    padding: 4px 8px;
  }
  .oc-msg-md :global(th) { background: var(--theme-card); }


  .oc-reasoning-row {
    margin: 0;
  }
  .oc-reasoning-trigger {
    display: flex;
    align-items: center;
    gap: 4px;
    width: 100%;
    background: transparent;
    border: none;
    padding: 0;
    cursor: pointer;
    font-family: inherit;
    text-align: left;
    opacity: 0.55;
  }
  .oc-reasoning-trigger:hover { opacity: 0.85; }
  .oc-reasoning-preview {
    flex: 1;
    font-size: 14px;
    color: var(--theme-muted);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-style: italic;
  }
  .oc-reasoning-toggle {
    font-size: 14px;
    flex-shrink: 0;
    color: var(--theme-muted);
  }
  .oc-reasoning-body {
    margin: 2px 0;
    padding: 8px 12px;
    font-size: 14px;
    line-height: 1.5;
    color: var(--theme-muted);
    background: var(--theme-card);
    border: 1px solid var(--theme-border);
    border-left: 3px solid #8b5cf6;
    border-radius: 4px;
    word-break: break-word;
  }

  .oc-tool {
    margin: 0;
  }
  .oc-tool-row {
    display: flex;
    align-items: center;
    gap: 5px;
    padding: 0;
    font-size: 14px;
    cursor: pointer;
    user-select: none;
  }
  .oc-tool-row:hover { opacity: 0.85; }
  .oc-tool-icon {
    flex-shrink: 0;
    color: var(--theme-bg-f);
  }
  .oc-tool-name {
    font-weight: 600;
    color: var(--theme-bg-f);
    font-size: 14px;
    flex-shrink: 0;
  }
  .oc-tool-file-icon {
    flex-shrink: 0;
    opacity: 0.85;
  }
  .oc-tool-file-name {
    font-size: 14px;
    color: var(--theme-bg-f);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    flex: 1;
    min-width: 0;
  }
  .oc-tool-cmd {
    font-family: 'Menlo, Monaco, Consolas, monospace';
    font-size: 14px;
    color: var(--theme-muted);
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    background: transparent;
    padding: 0;
  }
  .oc-tool-stats {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 14px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    flex-shrink: 0;
  }
  .oc-tool-add { color: #3fb950; }
  .oc-tool-del { color: #f85149; }
  .oc-tool-duration {
    font-size: 14px;
    color: var(--theme-muted);
    font-variant-numeric: tabular-nums;
    flex-shrink: 0;
  }
  .oc-tool-body { margin: 2px 0; }
  .oc-tool-running {
    padding: 8px 12px;
    font-size: 14px;
    color: var(--theme-muted);
    font-style: italic;
  }
  .oc-tool-output {
    margin: 0;
    padding: 10px 12px;
    font-size: 14px;
    line-height: 1.5;
    white-space: pre-wrap;
    word-break: break-all;
    max-height: 400px;
    overflow: auto;
    color: var(--theme-bg-f);
    font-family: 'Menlo, Monaco, Consolas, monospace';
    background: #0d1117;
  }
  .oc-tool-error {
    margin: 0;
    padding: 10px 12px;
    font-size: 14px;
    line-height: 1.5;
    white-space: pre-wrap;
    color: #ef4444;
    font-family: 'Menlo, Monaco, Consolas, monospace';
    background: rgba(239, 68, 68, 0.05);
  }
  .oc-tool-details {
    border-top: 1px solid var(--theme-border);
  }
  .oc-tool-details summary {
    padding: 4px 12px;
    font-size: 14px;
    color: var(--theme-muted);
    cursor: pointer;
  }
  .oc-tool-details pre {
    margin: 0;
    padding: 8px 12px;
    font-size: 14px;
    white-space: pre-wrap;
    color: var(--theme-muted);
    max-height: 200px;
    overflow: auto;
    font-family: 'Menlo, Monaco, Consolas, monospace';
  }

  .oc-file {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 4px 8px;
    font-size: 14px;
    color: var(--theme-primary);
    background: var(--theme-card);
    border: 1px solid var(--theme-border);
    border-radius: 4px;
    margin: 0;
  }
  .oc-step {
    padding: 4px 8px;
    font-size: 14px;
    color: var(--theme-muted);
    text-transform: uppercase;
    letter-spacing: 0.5px;
    text-align: center;
  }
  .oc-agent-card {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 4px 10px;
    font-size: 14px;
    color: #8b5cf6;
    font-weight: 600;
    background: rgba(139, 92, 246, 0.08);
    border: 1px solid rgba(139, 92, 246, 0.25);
    border-radius: 6px;
    margin: 0;
  }
  .oc-agent-icon { flex-shrink: 0; }
  .oc-unknown {
    padding: 4px 8px;
    font-size: 14px;
    color: var(--theme-muted);
    font-family: monospace;
  }
</style>
