<script>
  import {
    Terminal, FileText, Pencil, Search, Globe, Bot,
    GitPullRequestArrow, Wrench,
    FileCode, FileJson, FileImage, FileVideo, FileMusic,
    FileArchive, File, FileTerminal, FileCog, FileLock,
    Folder, Paperclip,
    ClipboardList, BookOpen,
  } from '@lucide/svelte'

  const map = {
    'terminal': Terminal,
    'file-text': FileText,
    'pencil': Pencil,
    'search': Search,
    'globe': Globe,
    'bot': Bot,
    'git-pull-request': GitPullRequestArrow,
    'wrench': Wrench,
    'file-code': FileCode,
    'file-json': FileJson,
    'file-image': FileImage,
    'file-video': FileVideo,
    'file-music': FileMusic,
    'file-archive': FileArchive,
    'file': File,
    'file-terminal': FileTerminal,
    'file-cog': FileCog,
    'file-lock': FileLock,
    'folder': Folder,
    'paperclip': Paperclip,
    'agent-build': Wrench,
    'agent-plan': ClipboardList,
    'agent-explore': Search,
    'agent-general': Bot,
    'agent-historian': BookOpen,
  }

  let { name, size = 14, strokeWidth = 1.75 } = $props()
  const Component = $derived(map[name] || Wrench)
</script>

<span class="oc-icon">
  <Component {size} strokeWidth={strokeWidth} />
</span>

<style>
  .oc-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: currentColor;
    transform: translateY(1px);
  }
  .oc-icon :global(svg) {
    display: block;
  }
</style>
