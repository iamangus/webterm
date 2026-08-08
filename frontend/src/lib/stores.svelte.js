import { api } from './api.js'

let _isDark = $state(false)
let _activePanel = $state('explorer')
let _currentFile = $state(null)
let _sidebarWidth = $state(270)
let _terminalVisible = $state(true)
let _terminalFullscreen = $state(false)
let _terminalHeight = $state(250)
let _branch = $state('')
let _editors = $state({})
let _modal = $state(null)
let _ctxMenu = $state(null)

let _ocStatus = $state({ configured: false, host: '', port: 4096 })
let _ocSessions = $state([])
let _ocActiveSession = $state(null)
let _ocMessages = $state([])
let _ocError = $state('')
let _ocProviders = $state([])
let _ocAgentList = $state([])
let _ocProviderDefaults = $state({})
let _ocSelectedProvider = $state(_loadOCSel('provider', ''))
let _ocSelectedModel = $state(_loadOCSel('model', ''))
let _ocSelectedAgent = $state(_loadOCSel('agent', ''))
let _ocSnippets = $state([])

// Theme
function _initTheme() {
  const stored = localStorage.getItem('__FRANKEN__')
  if (stored) {
    try { _isDark = JSON.parse(stored).mode === 'dark' } catch {}
  } else {
    _isDark = window.matchMedia('(prefers-color-scheme: dark)').matches
  }
  _applyTheme()
  window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', (e) => {
    if (!localStorage.getItem('__FRANKEN__')) {
      _isDark = e.matches
      _applyTheme()
    }
  })
}

function _applyTheme() {
  document.documentElement.classList.toggle('dark', _isDark)
}

function _loadOCSel(key, fallback) {
  try {
    const v = localStorage.getItem('oc-sel-' + key)
    return v === null ? fallback : v
  } catch {
    return fallback
  }
}

function _saveOCSel(key, value) {
  try {
    if (value) localStorage.setItem('oc-sel-' + key, value)
    else localStorage.removeItem('oc-sel-' + key)
  } catch {}
}

export function toggleTheme() {
  _isDark = !_isDark
  localStorage.setItem('__FRANKEN__', JSON.stringify({ mode: _isDark ? 'dark' : 'light' }))
  _applyTheme()
}

// File operations
export async function openFile(path) {
  const name = path.split('/').pop()
  try {
    const data = await api.get('/files/read?path=' + encodeURIComponent(path))
    _currentFile = { path, name, content: data.content }
  } catch (err) {
    console.error('Failed to read file:', err)
  }
}

export function closeFile() {
  _currentFile = null
}

export function saveFile(path, content) {
  api.post('/files/write', { path, content }).catch(console.error)
}

// Modal
export function showModal(title, bodyHTML, buttons) {
  _modal = { title, bodyHTML, buttons }
}

export function closeModal() {
  _modal = null
}

// Context menu
export function showCtxMenu(e, items) {
  e.preventDefault()
  _ctxMenu = { x: e.clientX, y: e.clientY, items }
}

export function closeCtxMenu() {
  _ctxMenu = null
}

// Initialize
_initTheme()

export const store = {
  get isDark() { return _isDark },
  set isDark(v) { _isDark = v },
  get activePanel() { return _activePanel },
  set activePanel(v) { _activePanel = v },
  get currentFile() { return _currentFile },
  set currentFile(v) { _currentFile = v },
  get sidebarWidth() { return _sidebarWidth },
  set sidebarWidth(v) { _sidebarWidth = v },
  get terminalVisible() { return _terminalVisible },
  set terminalVisible(v) { _terminalVisible = v },
  get terminalFullscreen() { return _terminalFullscreen },
  set terminalFullscreen(v) { _terminalFullscreen = v },
  get terminalHeight() { return _terminalHeight },
  set terminalHeight(v) { _terminalHeight = v },
  get branch() { return _branch },
  set branch(v) { _branch = v },
  get editors() { return _editors },
  set editors(v) { _editors = v },
  get modal() { return _modal },
  get ctxMenu() { return _ctxMenu },
  get ocStatus() { return _ocStatus },
  set ocStatus(v) { _ocStatus = v },
  get ocSessions() { return _ocSessions },
  set ocSessions(v) { _ocSessions = v },
  get ocActiveSession() { return _ocActiveSession },
  set ocActiveSession(v) { _ocActiveSession = v },
  get ocMessages() { return _ocMessages },
  set ocMessages(v) { _ocMessages = v },
  get ocError() { return _ocError },
  set ocError(v) { _ocError = v },
  get ocProviders() { return _ocProviders },
  set ocProviders(v) { _ocProviders = v },
  get ocAgentList() { return _ocAgentList },
  set ocAgentList(v) { _ocAgentList = v },
  get ocProviderDefaults() { return _ocProviderDefaults },
  set ocProviderDefaults(v) { _ocProviderDefaults = v },
  get ocSelectedProvider() { return _ocSelectedProvider },
  set ocSelectedProvider(v) { _ocSelectedProvider = v; _saveOCSel('provider', v) },
  get ocSelectedModel() { return _ocSelectedModel },
  set ocSelectedModel(v) { _ocSelectedModel = v; _saveOCSel('model', v) },
  get ocSelectedAgent() { return _ocSelectedAgent },
  set ocSelectedAgent(v) { _ocSelectedAgent = v; _saveOCSel('agent', v) },
  get ocSnippets() { return _ocSnippets },
  set ocSnippets(v) { _ocSnippets = v },
}
