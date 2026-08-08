<script>
  import loader from '@monaco-editor/loader'
  import { onMount } from 'svelte'
  import { store, saveFile } from '../lib/stores.svelte.js'
  import Welcome from './Welcome.svelte'
  import OpenCodeChat from './OpenCodeChat.svelte'

  let editorPaneEl
  let textareaEl
  let editor = $state(null)
  let monaco = $state(null)
  let ready = $state(false)
  let monacoErr = $state(false)

  onMount(async () => {
    try {
      loader.init()
      monaco = await loader.load()
    } catch (err) {
      console.error('Monaco failed to load:', err)
      monacoErr = true
    }
    ready = true
  })

  function getLanguage(path) {
    const ext = path.split('.').pop()?.toLowerCase()
    const map = {
      go: 'go', js: 'javascript', ts: 'typescript', tsx: 'typescript',
      jsx: 'javascript', py: 'python', rs: 'rust', rb: 'ruby',
      java: 'java', c: 'c', cpp: 'cpp', h: 'c', hpp: 'cpp',
      html: 'html', css: 'css', scss: 'scss', less: 'less',
      json: 'json', xml: 'xml', yaml: 'yaml', yml: 'yaml',
      md: 'markdown', sql: 'sql', sh: 'shell', bash: 'shell',
      dockerfile: 'dockerfile', toml: 'toml', mod: 'go',
      proto: 'protobuf', graphql: 'graphql', vue: 'html',
      lua: 'lua', r: 'r', swift: 'swift', kt: 'kotlin',
      makefile: 'makefile', diff: 'diff',
    }
    if (path.endsWith('Makefile') || path.endsWith('makefile')) return 'makefile'
    if (path.endsWith('Dockerfile')) return 'dockerfile'
    return map[ext] || 'plaintext'
  }

  function createEditor(file) {
    if (!monaco || !editorPaneEl) return
    if (editor) { editor.dispose(); editor = null }

    const e = monaco.editor.create(editorPaneEl, {
      value: file.content || '',
      language: getLanguage(file.path),
      theme: store.isDark ? 'vs-dark' : 'vs',
      automaticLayout: true,
      minimap: { enabled: true },
      fontSize: 13,
      lineNumbers: 'on',
      scrollBeyondLastLine: false,
      wordWrap: 'off',
      tabSize: 4,
      insertSpaces: false,
      renderWhitespace: 'selection',
      bracketPairColorization: { enabled: true },
      padding: { top: 8 },
    })

    e.onDidChangeModelContent(() => {
      const content = e.getValue()
      if (store.currentFile) {
        store.currentFile = { ...store.currentFile, content }
      }
      saveFile(file.path, content)
    })

    e.onDidChangeCursorPosition((evt) => {
      const el = document.getElementById('status-position')
      if (el) el.textContent = 'Ln ' + evt.position.lineNumber + ', Col ' + evt.position.column
    })

    const langEl = document.getElementById('status-language')
    if (langEl) langEl.textContent = getLanguage(file.path).charAt(0).toUpperCase() + getLanguage(file.path).slice(1)

    editor = e
  }

  let lastPath = $state(null)

  $effect(() => {
    if (!ready) return
    if (store.currentFile && !monacoErr && editorPaneEl) {
      if (!editor || lastPath !== store.currentFile.path) {
        lastPath = store.currentFile.path
        createEditor(store.currentFile)
      }
    }
    if (!store.currentFile && editor) {
      editor.dispose()
      editor = null
      lastPath = null
    }
  })

  $effect(() => {
    if (editor && ready) {
      monaco.editor.setTheme(store.isDark ? 'vs-dark' : 'vs')
    }
  })
</script>

<div class="editor-area">
  {#if store.ocActiveSession}
    <div class="file-header">
      <span class="file-header-name">◆ {store.ocActiveSession.title || 'OpenCode Chat'}</span>
      <button class="file-header-close" onclick={() => { store.ocActiveSession = null; store.ocMessages = [] }}>✕</button>
    </div>
    <OpenCodeChat />
  {:else if store.currentFile}
    <div class="file-header">
      <span class="file-header-name">{store.currentFile.name}</span>
      <button class="file-header-close" onclick={() => store.currentFile = null}>✕</button>
    </div>
    <div
      class="editor-pane"
      class:monaco-active={!!store.currentFile}
      bind:this={editorPaneEl}>
    </div>
    {#if store.currentFile && monacoErr}
      <textarea
        class="fallback-editor"
        bind:this={textareaEl}
        bind:value={store.currentFile.content}
        oninput={(e) => {
          store.currentFile = { ...store.currentFile, content: e.target.value }
          saveFile(store.currentFile.path, e.target.value)
        }}>
      </textarea>
    {/if}
  {:else}
    <Welcome />
  {/if}
</div>

<style>
  .editor-area {
    flex: 1;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    position: relative;
    min-height: 0;
  }
  .file-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 14px;
    min-height: var(--tab-height);
    background: var(--theme-card);
    border-bottom: 1px solid var(--theme-border);
  }
  .file-header-name {
    font-size: 13px;
    font-weight: 500;
    color: var(--theme-bg-f);
  }
  .file-header-close {
    background: transparent;
    border: none;
    color: var(--theme-muted);
    cursor: pointer;
    font-size: 14px;
    padding: 4px 8px;
    border-radius: 4px;
  }
  .file-header-close:hover {
    background: var(--theme-accent);
    color: var(--theme-bg-f);
  }
  .editor-pane {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    position: relative;
  }
  .editor-pane.monaco-active {
    display: block;
  }
  .fallback-editor {
    flex: 1;
    min-height: 0;
    background: var(--theme-bg);
    color: var(--theme-bg-f);
    border: none;
    padding: 16px;
    font-family: 'Menlo, Monaco, Consolas, monospace';
    font-size: 13px;
    line-height: 1.5;
    resize: none;
    outline: none;
    tab-size: 4;
  }
</style>
