<script lang="ts">
  import { onMount } from 'svelte'
  import Welcome from './components/Welcome.svelte'
  import DatabaseView from './components/DatabaseView.svelte'
  import SettingsDialog from './components/SettingsDialog.svelte'
  import EntryEditor from './components/EntryEditor.svelte'
  import GroupEditor from './components/GroupEditor.svelte'
  import NewDatabaseWizard from './components/NewDatabaseWizard.svelte'
  import UnlockDialog from './components/UnlockDialog.svelte'
  import TotpDialog from './components/TotpDialog.svelte'
  import GeneratorDialog from './components/GeneratorDialog.svelte'
  import AboutDialog from './components/AboutDialog.svelte'
  import MoveDialog from './components/MoveDialog.svelte'
  import MasterKeyDialog from './components/MasterKeyDialog.svelte'
  import DatabaseSettingsDialog from './components/DatabaseSettingsDialog.svelte'
  import ReportsDialog from './components/ReportsDialog.svelte'
  import CsvImportDialog from './components/CsvImportDialog.svelte'
  import MenuBar from './components/MenuBar.svelte'
  import Toolbar from './components/Toolbar.svelte'
  import StatusBar from './components/StatusBar.svelte'
  import Toaster from './components/Toaster.svelte'
  import { currentView, modal, loadSettings, tabs, settings } from './stores/app'
  import { get } from 'svelte/store'

  let ready = $state(false)

  onMount(async () => {
    await loadSettings()
    ready = true
    // quit must work from the welcome screen too (no DatabaseView mounted)
    const onQuit = () => import('./lib/actions').then((m) => m.quitApp())
    window.addEventListener('keepass:quit', onQuit)
    // reopen the last database if the user asked for it
    const s = get(settings)
    if (s.rememberLastFile && s.lastFile) {
      modal.set({ kind: 'unlock', payload: { path: s.lastFile } })
    }
    return () => window.removeEventListener('keepass:quit', onQuit)
  })

  // keyboard shortcuts (global, KeePassXC style)
  function onKeydown(e: KeyboardEvent) {
    if (!ready) return
    const mod = e.ctrlKey
    const hasTabs = get(tabs).length > 0
    if (mod && e.key === 'n') {
      modal.set({ kind: 'newDatabase', payload: {} })
      e.preventDefault()
    } else if (mod && e.key === 'o') {
      window.dispatchEvent(new CustomEvent('keepass:open'))
      e.preventDefault()
    } else if (mod && e.key === 's' && hasTabs) {
      window.dispatchEvent(new CustomEvent('keepass:save'))
      e.preventDefault()
    } else if (mod && e.key === 'f' && hasTabs) {
      window.dispatchEvent(new CustomEvent('keepass:search'))
      e.preventDefault()
    } else if (mod && e.key.toLowerCase() === 'b' && hasTabs) {
      window.dispatchEvent(new CustomEvent('keepass:toggleGroups'))
      e.preventDefault()
    } else if (mod && e.key === 'l' && hasTabs) {
      window.dispatchEvent(new CustomEvent('keepass:lock'))
      e.preventDefault()
    } else if (mod && e.shiftKey && e.key.toLowerCase() === 't' && hasTabs) {
      window.dispatchEvent(new CustomEvent('keepass:autoType'))
      e.preventDefault()
    } else if (mod && e.key.toLowerCase() === 'q') {
      window.dispatchEvent(new CustomEvent('keepass:quit'))
      e.preventDefault()
    } else if (e.key === 'F1') {
      modal.set({ kind: 'about', payload: {} })
      e.preventDefault()
    }
  }

  const view = $derived(
    $tabs.length > 0 && $currentView === 'welcome' ? 'database' : $currentView,
  )
</script>

<svelte:window onkeydown={onKeydown} />

{#if ready}
  <MenuBar />
  <Toolbar />
  {#if view === 'welcome'}
    <Welcome />
  {:else if view === 'database'}
    <DatabaseView />
  {/if}
  <StatusBar />

  {#if $modal.kind === 'settings'}
    <SettingsDialog />
  {:else if $modal.kind === 'entryEditor'}
    <EntryEditor />
  {:else if $modal.kind === 'groupEditor'}
    <GroupEditor />
  {:else if $modal.kind === 'newDatabase'}
    <NewDatabaseWizard />
  {:else if $modal.kind === 'unlock'}
    <UnlockDialog />
  {:else if $modal.kind === 'totpSetup' || $modal.kind === 'totpShow'}
    <TotpDialog mode={$modal.kind} />
  {:else if $modal.kind === 'generator'}
    <GeneratorDialog />
  {:else if $modal.kind === 'about'}
    <AboutDialog />
  {:else if $modal.kind === 'moveToGroup'}
    <MoveDialog />
  {:else if $modal.kind === 'masterKey'}
    <MasterKeyDialog />
  {:else if $modal.kind === 'databaseSettings'}
    <DatabaseSettingsDialog />
  {:else if $modal.kind === 'reportsHealth' || $modal.kind === 'reportsHibp' || $modal.kind === 'reportsStats'}
    <ReportsDialog />
  {:else if $modal.kind === 'csvImport'}
    <CsvImportDialog />
  {/if}

  <Toaster />
{/if}
