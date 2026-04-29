function refreshIcons(el) {
  if (window.Lucide && window.Lucide.createIcons) {
    window.Lucide.createIcons({ icons: window.Lucide.icons });
  }
}

function refreshIconsScoped(root) {
  if (!root) root = document;
  if (window.Lucide && window.Lucide.createIcons) {
    var elements = root.querySelectorAll ? root.querySelectorAll('[uk-icon]') : [];
    elements.forEach(function (el) {
      var val = el.getAttribute('uk-icon') || '';
      var iconMatch = val.match(/icon:\s*([^;]+)/);
      if (iconMatch) {
        el.setAttribute('data-lucide', iconMatch[1].trim());
      }
    });
    try {
      window.Lucide.createIcons({ icons: window.Lucide.icons, root: root });
    } catch (e) {
      window.Lucide.createIcons({ icons: window.Lucide.icons });
    }
  }
}

let monacoReady = false;
let monacoEditorLoaded = false;

const state = {
  currentFile: null,
  editors: {},
  terminalInstances: {},
  activeTerminal: 1,
  terminalCounter: 1,
  sidebarTerminalInstances: {},
  activeSidebarTerminal: 1,
  sidebarTerminalCounter: 1,
  rootPath: (function() {
    var el = document.getElementById('file-tree');
    return el && el.getAttribute('data-root-path') ? el.getAttribute('data-root-path') : '/';
  })(),
  isDark: document.documentElement.classList.contains('dark'),
  sidebarVisible: true,
  terminalVisible: true,
  splitVisible: false,
  terminalFullscreen: false,
};

function enterTerminalFullscreen() {
  state.terminalFullscreen = true;
  document.getElementById('app').classList.add('terminal-fullscreen');
  document.body.classList.add('terminal-fullscreen');
  var panel = document.getElementById('terminal-panel');
  panel.classList.remove('hidden');
  resizeAllEditors();
}

function exitTerminalFullscreen() {
  state.terminalFullscreen = false;
  document.getElementById('app').classList.remove('terminal-fullscreen');
  document.body.classList.remove('terminal-fullscreen');
  resizeAllEditors();
}

function initMonaco() {
  if (monacoEditorLoaded) return;
  monacoEditorLoaded = true;

  require.config({
    paths: {
      vs: 'https://cdn.jsdelivr.net/npm/monaco-editor@0.52.2/min/vs',
    },
  });

  require(['vs/editor/editor.main'], function () {
    monacoReady = true;

    document.querySelectorAll('.editor-pane').forEach(function (pane) {
      pane.classList.add('monaco-container');
    });

    if (state.currentFile) {
      createEditor(state.currentFile, 'editor-pane-1');
    }
  });
}

function getLanguage(path) {
  const ext = path.split('.').pop().toLowerCase();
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
    makefile: 'makefile', dif: 'diff',
  };
  if (path.endsWith('Makefile') || path.endsWith('makefile')) return 'makefile';
  if (path.endsWith('Dockerfile')) return 'dockerfile';
  return map[ext] || 'plaintext';
}

function createEditor(file, paneId) {
  if (state.editors[paneId]) {
    state.editors[paneId].dispose();
    delete state.editors[paneId];
  }

  const pane = document.getElementById(paneId);
  if (!pane) return;

  pane.style.display = 'block';
  pane.classList.add('monaco-container');

  const editor = monaco.editor.create(pane, {
    value: file.content || '',
    language: getLanguage(file.path),
    theme: state.isDark ? 'vs-dark' : 'vs',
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
  });

  editor.onDidChangeModelContent(function () {
    file.content = editor.getValue();
    saveFile(file.path, editor.getValue());
  });

  editor.onDidChangeCursorPosition(function (e) {
    document.getElementById('status-position').textContent =
      'Ln ' + e.position.lineNumber + ', Col ' + e.position.column;
  });

  state.editors[paneId] = editor;
  updateStatusLanguage(file.path);
}

function openFile(path) {
  state.currentFile = {
    path: path,
    name: path.split('/').pop(),
    content: '',
  };

  fetch('/api/files/read?path=' + encodeURIComponent(path))
    .then(function (r) {
      if (!r.ok) throw new Error('Failed to read file');
      return r.json();
    })
    .then(function (data) {
      state.currentFile.content = data.content;

      if (monacoReady) {
        createEditor(state.currentFile, 'editor-pane-1');
      }

      document.getElementById('welcome-screen').style.display = 'none';
      document.getElementById('editor-pane-1').style.display = 'block';
      document.getElementById('file-header').style.display = 'flex';
      document.getElementById('file-header-name').textContent = state.currentFile.name;
    })
    .catch(function (err) {
      console.error('Failed to open file:', err);
    });
}

function closeCurrentFile() {
  if (state.editors['editor-pane-1']) {
    state.editors['editor-pane-1'].dispose();
    delete state.editors['editor-pane-1'];
  }
  state.currentFile = null;
  document.getElementById('welcome-screen').style.display = 'flex';
  document.getElementById('editor-pane-1').style.display = 'none';
  document.getElementById('file-header').style.display = 'none';
  document.getElementById('file-header-name').textContent = '';
  document.getElementById('status-language').textContent = '';
  document.getElementById('status-position').textContent = '';
}

function saveFile(path, content) {
  var form = new FormData();
  form.append('path', path);
  form.append('content', content);

  fetch('/api/files/write', { method: 'POST', body: form });
}

function updateStatusLanguage(path) {
  var lang = getLanguage(path);
  document.getElementById('status-language').textContent = lang.charAt(0).toUpperCase() + lang.slice(1);
}

function escapeHtml(str) {
  var div = document.createElement('div');
  div.appendChild(document.createTextNode(str));
  return div.innerHTML;
}

function treeItemClick(el) {
  var path = el.getAttribute('data-path');
  var isDir = el.getAttribute('data-is-dir') === 'true';

  if (isDir) {
    var chevron = el.querySelector('.tree-chevron');
    var children = el.parentElement.querySelector('.tree-children');
    if (!children) return;

    if (children.style.display === 'none' || children.innerHTML === '') {
      chevron.classList.add('expanded');
      children.style.display = 'block';
      loadTreeChildren(path, children);
    } else {
      chevron.classList.remove('expanded');
      children.style.display = 'none';
    }
  } else {
    openFile(path);
    document.querySelectorAll('.tree-item-row.selected').forEach(function (e) { e.classList.remove('selected'); });
    el.classList.add('selected');
  }
}

function loadTreeChildren(path, container) {
  fetch('/api/fs/tree?path=' + encodeURIComponent(path))
    .then(function (r) { return r.text(); })
    .then(function (html) {
      container.innerHTML = html;
      refreshIconsScoped(container);
    });
}

function loadRootTree() {
  fetch('/api/fs/tree?path=' + encodeURIComponent(state.rootPath))
    .then(function (r) { return r.text(); })
    .then(function (html) {
      document.getElementById('file-tree').innerHTML = html;
      refreshIconsScoped(document.getElementById('file-tree'));
    });
}

function switchPanel(panelName) {
  if (panelName === 'terminal') {
    if (state.terminalFullscreen) {
      exitTerminalFullscreen();
      switchPanel('explorer');
      return;
    }
    enterTerminalFullscreen();
    document.querySelectorAll('.activity-btn[data-panel]').forEach(function (b) { b.classList.remove('active'); });
    var btn = document.querySelector('.activity-btn[data-panel="terminal"]');
    if (btn) btn.classList.add('active');
    return;
  }

  if (state.terminalFullscreen) {
    exitTerminalFullscreen();
  }

  document.querySelectorAll('.sidebar-panel').forEach(function (p) { p.classList.remove('active'); });
  document.querySelectorAll('.activity-btn[data-panel]').forEach(function (b) { b.classList.remove('active'); });

  var panel = document.getElementById('panel-' + panelName);
  var btn = document.querySelector('.activity-btn[data-panel="' + panelName + '"]');
  if (panel) panel.classList.add('active');
  if (btn) btn.classList.add('active');

  if (panelName === 'git') {
    loadGitStatus();
  }
}

function toggleTheme() {
  state.isDark = !state.isDark;
  document.documentElement.classList.toggle('dark', state.isDark);

  var franken = JSON.parse(localStorage.getItem('__FRANKEN__') || '{}');
  franken.mode = state.isDark ? 'dark' : 'light';
  localStorage.setItem('__FRANKEN__', JSON.stringify(franken));

  if (monacoReady) {
    Object.values(state.editors).forEach(function (editor) {
      monaco.editor.setTheme(state.isDark ? 'vs-dark' : 'vs');
    });
  }

  Object.values(state.terminalInstances).forEach(function (inst) {
    inst.term.options.theme = state.isDark ? {
      background: '#0c0c0c',
      foreground: '#e5e5e5',
      cursor: '#e5e5e5',
      selectionBackground: '#27272a',
      black: '#18181b',
      red: '#f87171',
      green: '#4ade80',
      yellow: '#facc15',
      blue: '#60a5fa',
      magenta: '#c084fc',
      cyan: '#22d3ee',
      white: '#e5e5e5',
      brightBlack: '#3f3f46',
      brightRed: '#f87171',
      brightGreen: '#4ade80',
      brightYellow: '#facc15',
      brightBlue: '#60a5fa',
      brightMagenta: '#c084fc',
      brightCyan: '#22d3ee',
      brightWhite: '#ffffff',
    } : {
      background: '#ffffff',
      foreground: '#1a1a1a',
      cursor: '#1a1a1a',
      selectionBackground: '#f3f4f6',
      black: '#1a1a1a',
      red: '#dc2626',
      green: '#16a34a',
      yellow: '#ca8a04',
      blue: '#2563eb',
      magenta: '#9333ea',
      cyan: '#0891b2',
      white: '#e5e5e5',
      brightBlack: '#6b7280',
      brightRed: '#dc2626',
      brightGreen: '#16a34a',
      brightYellow: '#ca8a04',
      brightBlue: '#2563eb',
      brightMagenta: '#9333ea',
      brightCyan: '#0891b2',
      brightWhite: '#ffffff',
    };
    try { inst.term.refresh(0, inst.term.rows - 1); } catch (e) {}
  });
}

function createSidebarTerminalTab() {
  state.sidebarTerminalCounter++;
  var id = state.sidebarTerminalCounter;
  state.activeSidebarTerminal = id;

  var tabsEl = document.getElementById('sidebar-terminal-tabs');
  var plusBtn = tabsEl.querySelector('button:last-child');

  var tab = document.createElement('button');
  tab.className = 'sidebar-terminal-tab';
  tab.setAttribute('data-term', id);
  tab.textContent = 'Term ' + id;
  tab.onclick = function () { switchSidebarTerminalTab(id); };
  tabsEl.insertBefore(tab, plusBtn);

  switchSidebarTerminalTab(id);
  createSidebarTerminal(id);
}

function switchSidebarTerminalTab(id) {
  document.querySelectorAll('.sidebar-terminal-tab').forEach(function (t) { t.classList.remove('active'); });
  var tab = document.querySelector('.sidebar-terminal-tab[data-term="' + id + '"]');
  if (tab) tab.classList.add('active');

  Object.keys(state.sidebarTerminalInstances).forEach(function (key) {
    state.sidebarTerminalInstances[key].element.style.display = key == id ? 'block' : 'none';
  });

  state.activeSidebarTerminal = id;

  if (!state.sidebarTerminalInstances[id]) {
    createSidebarTerminal(id);
  } else {
    setTimeout(function () {
      var inst = state.sidebarTerminalInstances[id];
      if (inst && inst.fit) {
        try { inst.fit.fit(); } catch (e) {}
      }
    }, 50);
  }
}

function createSidebarTerminal(id) {
  var container = document.getElementById('sidebar-terminal-container');
  var termEl = document.createElement('div');
  termEl.style.height = '100%';
  termEl.style.display = id === state.activeSidebarTerminal ? 'block' : 'none';
  container.appendChild(termEl);

  var term = new Terminal({
    cursorBlink: true,
    fontSize: 12,
    fontFamily: 'Menlo, Monaco, Consolas, monospace',
    theme: state.isDark ? {
      background: 'transparent',
      foreground: '#e5e5e5',
      cursor: '#e5e5e5',
      selectionBackground: '#27272a',
      black: '#18181b',
      red: '#f87171',
      green: '#4ade80',
      yellow: '#facc15',
      blue: '#60a5fa',
      magenta: '#c084fc',
      cyan: '#22d3ee',
      white: '#e5e5e5',
      brightBlack: '#3f3f46',
      brightRed: '#f87171',
      brightGreen: '#4ade80',
      brightYellow: '#facc15',
      brightBlue: '#60a5fa',
      brightMagenta: '#c084fc',
      brightCyan: '#22d3ee',
      brightWhite: '#ffffff',
    } : {
      background: 'transparent',
      foreground: '#1a1a1a',
      cursor: '#1a1a1a',
      selectionBackground: '#f3f4f6',
      black: '#1a1a1a',
      red: '#dc2626',
      green: '#16a34a',
      yellow: '#ca8a04',
      blue: '#2563eb',
      magenta: '#9333ea',
      cyan: '#0891b2',
      white: '#e5e5e5',
      brightBlack: '#6b7280',
      brightRed: '#dc2626',
      brightGreen: '#16a34a',
      brightYellow: '#ca8a04',
      brightBlue: '#2563eb',
      brightMagenta: '#9333ea',
      brightCyan: '#0891b2',
      brightWhite: '#ffffff',
    },
  });

  var fitAddon = new FitAddon.FitAddon();
  term.loadAddon(fitAddon);
  term.loadAddon(new WebLinksAddon.WebLinksAddon());
  term.open(termEl);

  setTimeout(function () { fitAddon.fit(); }, 100);

  var protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
  var ws = new WebSocket(protocol + '//' + location.host + '/api/terminal/ws');
  ws.binaryType = 'arraybuffer';

  ws.onopen = function () {
    term.onData(function (data) { ws.send(new TextEncoder().encode(data)); });
  };

  ws.onmessage = function (event) {
    var data = event.data;
    if (data instanceof ArrayBuffer) {
      term.write(new Uint8Array(data));
    } else {
      term.write(data);
    }
  };

  ws.onclose = function () {
    term.write('\r\n\x1b[90m[disconnected]\x1b[0m\r\n');
  };

  state.sidebarTerminalInstances[id] = {
    term: term,
    element: termEl,
    fit: fitAddon,
    ws: ws,
  };
}

function toggleTerminal() {
  if (state.terminalFullscreen) {
    exitTerminalFullscreen();
    switchPanel('explorer');
    return;
  }
  var panel = document.getElementById('terminal-panel');
  state.terminalVisible = !state.terminalVisible;
  panel.classList.toggle('hidden', !state.terminalVisible);
  if (state.terminalVisible) {
    resizeAllEditors();
  }
}

function createTerminalTab() {
  state.terminalCounter++;
  var id = state.terminalCounter;
  state.activeTerminal = id;

  var tabsEl = document.querySelector('.terminal-tabs');
  var plusBtn = tabsEl.querySelector('button:last-child');

  var tab = document.createElement('div');
  tab.className = 'terminal-tab';
  tab.setAttribute('data-term', id);
  tab.innerHTML = '<span class="tab-name">Terminal ' + id + '</span>' +
    '<span class="tab-close" onclick="closeTerminalTab(' + id + ', event)">×</span>';
  tab.onclick = function (e) {
    if (!e.target.closest('.tab-close')) {
      switchTerminalTab(id);
    }
  };
  tabsEl.insertBefore(tab, plusBtn);

  switchTerminalTab(id);
}

function closeTerminalTab(id, event) {
  if (event) event.stopPropagation();

  var inst = state.terminalInstances[id];
  if (inst) {
    try { inst.ws.close(); } catch (e) {}
    try { inst.term.dispose(); } catch (e) {}
    if (inst.element && inst.element.parentNode) {
      inst.element.parentNode.removeChild(inst.element);
    }
    delete state.terminalInstances[id];
  }

  var tab = document.querySelector('.terminal-tab[data-term="' + id + '"]');
  if (tab && tab.parentNode) {
    tab.parentNode.removeChild(tab);
  }

  var remainingIds = Object.keys(state.terminalInstances).map(Number);
  if (remainingIds.length === 0) {
    state.terminalCounter = 1;
    state.activeTerminal = 1;
    var tabsEl = document.querySelector('.terminal-tabs');
    var plusBtn = tabsEl.querySelector('button:last-child');
    var newTab = document.createElement('button');
    newTab.className = 'terminal-tab active';
    newTab.setAttribute('data-term', '1');
    newTab.textContent = 'Terminal';
    newTab.onclick = function () { switchTerminalTab(1); };
    tabsEl.insertBefore(newTab, plusBtn);
    createTerminal(1);
  } else if (state.activeTerminal === id) {
    switchTerminalTab(remainingIds[0]);
  }
}

function switchTerminalTab(id) {
  document.querySelectorAll('.terminal-tab').forEach(function (t) { t.classList.remove('active'); });
  var tab = document.querySelector('.terminal-tab[data-term="' + id + '"]');
  if (tab) tab.classList.add('active');

  Object.keys(state.terminalInstances).forEach(function (key) {
    state.terminalInstances[key].element.style.display = key == id ? 'block' : 'none';
  });

  state.activeTerminal = id;

  if (!state.terminalInstances[id]) {
    createTerminal(id);
  }
}

function createTerminal(id) {
  var container = document.getElementById('terminal-container');
  var termEl = document.createElement('div');
  termEl.style.height = '100%';
  termEl.style.display = id === state.activeTerminal ? 'block' : 'none';
  container.appendChild(termEl);

  var term = new Terminal({
    cursorBlink: true,
    fontSize: 13,
    fontFamily: 'Menlo, Monaco, Consolas, monospace',
    theme: state.isDark ? {
      background: '#0c0c0c',
      foreground: '#e5e5e5',
      cursor: '#e5e5e5',
      selectionBackground: '#27272a',
      black: '#18181b',
      red: '#f87171',
      green: '#4ade80',
      yellow: '#facc15',
      blue: '#60a5fa',
      magenta: '#c084fc',
      cyan: '#22d3ee',
      white: '#e5e5e5',
      brightBlack: '#3f3f46',
      brightRed: '#f87171',
      brightGreen: '#4ade80',
      brightYellow: '#facc15',
      brightBlue: '#60a5fa',
      brightMagenta: '#c084fc',
      brightCyan: '#22d3ee',
      brightWhite: '#ffffff',
    } : {
      background: '#ffffff',
      foreground: '#1a1a1a',
      cursor: '#1a1a1a',
      selectionBackground: '#f3f4f6',
      black: '#1a1a1a',
      red: '#dc2626',
      green: '#16a34a',
      yellow: '#ca8a04',
      blue: '#2563eb',
      magenta: '#9333ea',
      cyan: '#0891b2',
      white: '#e5e5e5',
      brightBlack: '#6b7280',
      brightRed: '#dc2626',
      brightGreen: '#16a34a',
      brightYellow: '#ca8a04',
      brightBlue: '#2563eb',
      brightMagenta: '#9333ea',
      brightCyan: '#0891b2',
      brightWhite: '#ffffff',
    },
  });

  var fitAddon = new FitAddon.FitAddon();
  term.loadAddon(fitAddon);
  term.loadAddon(new WebLinksAddon.WebLinksAddon());
  term.open(termEl);

  setTimeout(function () { fitAddon.fit(); }, 100);

  var protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
  var ws = new WebSocket(protocol + '//' + location.host + '/api/terminal/ws');
  ws.binaryType = 'arraybuffer';

  ws.onopen = function () {
    term.onData(function (data) { ws.send(new TextEncoder().encode(data)); });
  };

  ws.onmessage = function (event) {
    var data = event.data;
    if (data instanceof ArrayBuffer) {
      term.write(new Uint8Array(data));
    } else {
      term.write(data);
    }
  };

  ws.onclose = function () {
    term.write('\r\n\x1b[90m[disconnected]\x1b[0m\r\n');
  };

  state.terminalInstances[id] = {
    term: term,
    element: termEl,
    fit: fitAddon,
    ws: ws,
  };
}

function resizeAllEditors() {
  setTimeout(function () {
    Object.values(state.terminalInstances).forEach(function (inst) {
      try { inst.fit.fit(); } catch (e) {}
    });
    Object.values(state.sidebarTerminalInstances).forEach(function (inst) {
      try { inst.fit.fit(); } catch (e) {}
    });
    Object.values(state.editors).forEach(function (editor) {
      editor.layout();
    });
  }, 50);
}

function loadGitStatus() {
  fetch('/api/git/status')
    .then(function (r) { return r.json(); })
    .then(function (data) {
      var el = document.getElementById('git-status');
      el.innerHTML = '';

      if (data.branch) {
        document.getElementById('status-branch').textContent = data.branch;
      }

      if (data.staged && data.staged.length > 0) {
        var title = document.createElement('div');
        title.className = 'git-section-title';
        title.textContent = 'Staged Changes (' + data.staged.length + ')';
        el.appendChild(title);
        data.staged.forEach(function (f) { el.appendChild(gitFileEl(f)); });
      }

      if (data.modified && data.modified.length > 0) {
        var title = document.createElement('div');
        title.className = 'git-section-title';
        title.textContent = 'Changes (' + data.modified.length + ')';
        el.appendChild(title);
        data.modified.forEach(function (f) { el.appendChild(gitFileEl(f)); });
      }

      if (data.untracked && data.untracked.length > 0) {
        var title = document.createElement('div');
        title.className = 'git-section-title';
        title.textContent = 'Untracked (' + data.untracked.length + ')';
        el.appendChild(title);
        data.untracked.forEach(function (f) { el.appendChild(gitFileEl(f)); });
      }
    })
    .catch(function () {
      document.getElementById('git-status').innerHTML =
        '<div style="padding:8px;color:var(--uk-muted-f)">Not a git repository</div>';
    });
}

function gitFileEl(f) {
  var el = document.createElement('div');
  el.className = 'git-file';
  el.innerHTML =
    '<span>' + escapeHtml(f.name) + '</span>' +
    '<span class="git-file-status ' + f.status + '">' + f.status + '</span>';
  el.onclick = function () { openFile(f.path); };
  return el;
}

function showNewFileModal() {
  showModal('New File', '<input class="uk-input" id="modal-input" placeholder="path/to/newfile.txt" autofocus>', [
    { text: 'Create', primary: true, action: createNewFile },
    { text: 'Cancel', action: closeModal },
  ]);
}

function showNewFolderModal() {
  showModal('New Folder', '<input class="uk-input" id="modal-input" placeholder="path/to/newfolder" autofocus>', [
    { text: 'Create', primary: true, action: createNewFolder },
    { text: 'Cancel', action: closeModal },
  ]);
}

function showModal(title, bodyHtml, buttons) {
  document.getElementById('modal-title').textContent = title;
  document.getElementById('modal-body').innerHTML = bodyHtml;
  document.getElementById('modal-footer').innerHTML = '';

    buttons.forEach(function (btn) {
      var el = document.createElement('button');
      el.className = 'uk-button' + (btn.primary ? ' uk-button-primary' : ' uk-button-default');
      el.textContent = btn.text;
      el.onclick = btn.action;
      document.getElementById('modal-footer').appendChild(el);
    });
  document.getElementById('modal-overlay').style.display = 'block';
  document.getElementById('modal').style.display = 'block';

  setTimeout(function () {
    var input = document.getElementById('modal-input');
    if (input) {
      input.focus();
      input.onkeydown = function (e) {
        if (e.key === 'Enter') {
          buttons.find(function (b) { return b.primary; }).action();
        }
        if (e.key === 'Escape') {
          closeModal();
        }
      };
    }
  }, 50);
}

function closeModal() {
  document.getElementById('modal-overlay').style.display = 'none';
  document.getElementById('modal').style.display = 'none';
}

function createNewFile() {
  var path = document.getElementById('modal-input').value.trim();
  if (!path) return;
  if (!path.startsWith('/')) path = '/' + path;

  var form = new FormData();
  form.append('path', path);
  form.append('content', '');

  fetch('/api/files/write', { method: 'POST', body: form })
    .then(function (r) {
      if (r.ok) {
        closeModal();
        loadRootTree();
        openFile(path);
      }
    });
}

function createNewFolder() {
  var path = document.getElementById('modal-input').value.trim();
  if (!path) return;
  if (!path.startsWith('/')) path = '/' + path;

  var form = new FormData();
  form.append('path', path);

  fetch('/api/fs/mkdir', { method: 'POST', body: form })
    .then(function (r) {
      if (r.ok) {
        closeModal();
        loadRootTree();
      }
    });
}

function collapseAll() {
  document.querySelectorAll('.tree-children').forEach(function (el) {
    el.style.display = 'none';
    el.innerHTML = '';
  });
  document.querySelectorAll('.tree-chevron.expanded').forEach(function (el) {
    el.classList.remove('expanded');
  });
}

function showContextMenu(e, items) {
  e.preventDefault();
  var menu = document.getElementById('context-menu');
  menu.innerHTML = '';

  items.forEach(function (item) {
    if (item.sep) {
      var sep = document.createElement('div');
      sep.className = 'my-1.5';
      sep.style.height = '1px';
      sep.style.background = 'var(--uk-border)';
      menu.appendChild(sep);
      return;
    }
    var el = document.createElement('div');
    el.className = 'context-menu-item text-sm cursor-pointer transition-all rounded-md px-3 py-2';
    el.style.color = 'var(--uk-drop-f, var(--uk-bg-f))';
    el.onmouseenter = function() { el.style.background = 'var(--uk-accent)'; };
    el.onmouseleave = function() { el.style.background = 'transparent'; };
    el.textContent = item.label;
    el.onclick = function () {
      menu.style.display = 'none';
      item.action();
    };
    menu.appendChild(el);
  });

  menu.style.display = 'block';
  menu.style.left = e.clientX + 'px';
  menu.style.top = e.clientY + 'px';

  setTimeout(function () {
    document.addEventListener('click', function handler() {
      menu.style.display = 'none';
      document.removeEventListener('click', handler);
    });
  }, 0);
}

function initResizers() {
  var sidebarResizer = document.getElementById('sidebar-resizer');
  var sidebar = document.getElementById('sidebar');
  var terminalResizer = document.getElementById('terminal-resizer');
  var terminalPanel = document.getElementById('terminal-panel');

  var isResizingSidebar = false;
  var isResizingTerminal = false;

  sidebarResizer.addEventListener('mousedown', function (e) {
    isResizingSidebar = true;
    sidebarResizer.classList.add('resizing');
    document.body.style.cursor = 'col-resize';
    document.body.style.userSelect = 'none';
    e.preventDefault();
  });

  terminalResizer.addEventListener('mousedown', function (e) {
    isResizingTerminal = true;
    terminalResizer.classList.add('resizing');
    document.body.style.cursor = 'row-resize';
    document.body.style.userSelect = 'none';
    e.preventDefault();
  });

  document.addEventListener('mousemove', function (e) {
    if (isResizingSidebar) {
      var newWidth = e.clientX - 48;
      if (newWidth >= 180 && newWidth <= 500) {
        sidebar.style.width = newWidth + 'px';
        resizeAllEditors();
      }
    }
    if (isResizingTerminal) {
      var mainArea = document.getElementById('main-area');
      var rect = mainArea.getBoundingClientRect();
      var newHeight = rect.bottom - e.clientY;
      if (newHeight >= 100 && newHeight <= rect.height - 100) {
        terminalPanel.style.height = newHeight + 'px';
        resizeAllEditors();
      }
    }
  });

  document.addEventListener('mouseup', function () {
    if (isResizingSidebar) {
      isResizingSidebar = false;
      sidebarResizer.classList.remove('resizing');
      document.body.style.cursor = '';
      document.body.style.userSelect = '';
      resizeAllEditors();
    }
    if (isResizingTerminal) {
      isResizingTerminal = false;
      terminalResizer.classList.remove('resizing');
      document.body.style.cursor = '';
      document.body.style.userSelect = '';
      resizeAllEditors();
    }
  });
}

function initKeyboardShortcuts() {
  document.addEventListener('keydown', function (e) {
    if ((e.ctrlKey || e.metaKey) && e.key === 's') {
      e.preventDefault();
      if (state.currentFile && state.editors['editor-pane-1']) {
        saveFile(state.currentFile.path, state.editors['editor-pane-1'].getValue());
      }
    }
    if ((e.ctrlKey || e.metaKey) && e.key === 'w') {
      e.preventDefault();
      if (state.currentFile) {
        closeCurrentFile();
      }
    }
    if ((e.ctrlKey || e.metaKey) && e.key === '`') {
      e.preventDefault();
      toggleTerminal();
    }
    if ((e.ctrlKey || e.metaKey) && e.key === 'p') {
      e.preventDefault();
      switchPanel('explorer');
    }
  });
}

document.addEventListener('DOMContentLoaded', function () {
  initMonaco();
  loadRootTree();
  createTerminal(1);
  initResizers();
  initKeyboardShortcuts();

  // Process any static uk-icon elements and run Lucide
  setTimeout(function () {
    refreshIconsScoped(document);
  }, 100);

  window.addEventListener('popstate', function (e) {
    var path = window.location.pathname.replace(/^\/~/, '') || '/';
    state.rootPath = path;
    loadRootTree();
  });

  window.addEventListener('resize', resizeAllEditors);
});
