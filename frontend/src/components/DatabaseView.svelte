<script lang="ts">
  import { onMount } from 'svelte'
  import { get } from 'svelte/store'
  import {
    t,
    tabs,
    activeTabId,
    settings,
    selectGroup,
    selectEntry,
    refreshTree,
    refreshEntries,
    markDirty,
    toast,
    modal,
    copyText,
  } from '../stores/app'
  import GroupTree from './GroupTree.svelte'
  import EntryTable from './EntryTable.svelte'
  import EntryPreview from './EntryPreview.svelte'
  import ContextMenu from './ContextMenu.svelte'
  import { afterMutation } from '../lib/actions'
  import { currentTabStore } from '../stores/app'
  import * as api from '../../wailsjs/go/main/App'

  const T = $derived($t)
  const tab = $derived($currentTabStore)
  const showGroups = $derived($settings.showGroupPanel)
  const showPreview = $derived($settings.showPreviewPanel)

  let searchBox = $state<HTMLInputElement | null>(null)
  let ctxMenu = $state<{ x: number; y: number; kind: 'entry' | 'group'; groupId?: string } | null>(null)

  // ---------- selection effects ----------
  let loadedGroupId = $state<string>('')

  $effect(() => {
    if (tab && !tab.searchMode && tab.selectedGroupId !== loadedGroupId) {
      loadedGroupId = tab.selectedGroupId
      refreshEntries(tab)
    }
  })

  $effect(() => {
    if (tab?.searchMode) {
      tab.searchQuery
      doSearch()
    }
  })

  async function doSearch() {
    if (!tab) return
    if (!tab.searchQuery.trim()) {
      const all = await api.Search(tab.info.id, 'is:*', '')
      void all // empty query handled below
    }
    const q = tab.searchQuery.trim()
    if (!q) {
      // exit search mode when cleared
      tabs.update((all) =>
        all.map((x) => (x.info.id === tab.info.id ? { ...x, searchMode: false, searchResults: [] } : x)),
      )
      return
    }
    const rows = await api.Search(tab.info.id, q, '')
    tabs.update((all) =>
      all.map((x) => (x.info.id === tab.info.id ? { ...x, searchResults: rows } : x)),
    )
  }

  function startSearch() {
    if (!tab) return
    tabs.update((all) =>
      all.map((x) => (x.info.id === tab.info.id ? { ...x, searchMode: true } : x)),
    )
    requestAnimationFrame(() => searchBox?.focus())
  }

  function exitSearch() {
    if (!tab) return
    tabs.update((all) =>
      all.map((x) => (x.info.id === tab.info.id ? { ...x, searchMode: false, searchQuery: '', searchResults: [] } : x)),
    )
    refreshEntries(currentTab()!)
  }

  // ---------- context menu ----------
  function onEntryContext(e: CustomEvent) {
    ctxMenu = { x: e.detail.x, y: e.detail.y, kind: 'entry' }
  }

  function onGroupContext(e: CustomEvent) {
    ctxMenu = { x: e.detail.x, y: e.detail.y, kind: 'group', groupId: e.detail.groupId }
  }

  // ---------- event bus handlers (menus/toolbar/shortcuts) ----------
  const handlers: Record<string, () => void> = {
    'keepass:newEntry': () => tab && modal.set({ kind: 'entryEditor', payload: { mode: 'new', groupId: tab.selectedGroupId } }),
    'keepass:editEntry': () =>
      tab && tab.selectedEntryId && modal.set({ kind: 'entryEditor', payload: { mode: 'edit', entryId: tab.selectedEntryId } }),
    'keepass:newGroup': () =>
      tab && modal.set({ kind: 'groupEditor', payload: { mode: 'new', parentGroupId: tab.selectedGroupId } }),
    'keepass:editGroup': () =>
      tab && modal.set({ kind: 'groupEditor', payload: { mode: 'edit', groupId: tab.selectedGroupId } }),
    'keepass:search': startSearch,
    'keepass:toggleGroups': () => settings.update((s) => ({ ...s, showGroupPanel: !s.showGroupPanel })),
    'keepass:copyUsername': async () => {
      const e = currentSelected()
      if (e?.username) copyText(e.username)
    },
    'keepass:copyPassword': async () => {
      const e = currentSelected()
      if (e?.password) copyText(e.password)
    },
    'keepass:copyURL': async () => {
      const e = currentSelected()
      if (e?.url) copyText(e.url)
    },
    'keepass:totpShow': () =>
      tab && tab.selectedEntryId && modal.set({ kind: 'totpShow', payload: { entryId: tab.selectedEntryId } }),
    'keepass:totpSetup': () =>
      tab && tab.selectedEntryId && modal.set({ kind: 'totpSetup', payload: { entryId: tab.selectedEntryId } }),
    'keepass:moveToGroup': () =>
      tab && tab.selectedEntryId && modal.set({ kind: 'moveToGroup', payload: { entryId: tab.selectedEntryId } }),
    'keepass:emptyBin': async () => {
      if (!tab) return
      const ok = await api.ConfirmQuestion(T('emptyRecycleBinTitle'), T('emptyRecycleBinMessage'))
      if (!ok) return
      const res = await api.EmptyRecycleBin(tab.info.id)
      if (res.ok) afterMutation(tab.info.id)
      else toast(String(res.error), 'error')
    },
    'keepass:sortAZ': () => tab && api.SortGroup(tab.info.id, tab.selectedGroupId, false).then(() => afterMutation(tab.info.id)),
    'keepass:sortZA': () => tab && api.SortGroup(tab.info.id, tab.selectedGroupId, true).then(() => afterMutation(tab.info.id)),
    'keepass:deleteEntry': async () => {
      if (!tab || !tab.selectedEntryId) return
      const e = currentSelected()
      if (get(settings).confirmDelete && e) {
        const ok = await api.ConfirmQuestion(T('menuDeleteEntry'), `${T('confirmDeleteEntry')}\n\n${e.title}`)
        if (!ok) return
      }
      const res = await api.DeleteEntry(tab.info.id, tab.selectedEntryId, false)
      if (res.ok) {
        selectEntry(tab.info.id, null)
        afterMutation(tab.info.id)
      } else toast(String(res.error), 'error')
    },
    'keepass:deleteGroup': async () => {
      if (!tab) return
      const node = findGroup(tab.tree, tab.selectedGroupId)
      if (!node) return
      if (get(settings).confirmDelete) {
        const ok = await api.ConfirmQuestion(T('menuDeleteGroup'), `${T('confirmDeleteGroup')}\n\n${node.name}`)
        if (!ok) return
      }
      const res = await api.DeleteGroup(tab.info.id, tab.selectedGroupId, false)
      if (res.ok) {
        selectGroup(tab.info.id, tab.tree?.id ?? '')
        afterMutation(tab.info.id)
      } else toast(String(res.error), 'error')
    },
    'keepass:duplicateEntry': async () => {
      if (!tab || !tab.selectedEntryId) return
      const res = await api.DuplicateEntry(tab.info.id, tab.selectedEntryId)
      if (res.ok) {
        const entry = (res as any).entry
        if (entry?.id) selectEntry(tab.info.id, entry.id)
        afterMutation(tab.info.id)
      } else toast(String(res.error), 'error')
    },
    'keepass:autoType': async () => {
      if (!tab || !tab.selectedEntryId) return
      toast(T('autoTypeSwitchWindow'))
      const res = await api.AutoTypeEntry(tab.info.id, tab.selectedEntryId, 2000)
      if (!res.ok) toast(String(res.error), 'error')
    },
    'keepass:exportCsv': async () => {
      if (!tab) return
      const base = (tab.info.fileName || 'database').replace(/\.kdbx$/i, '')
      const path = await api.SaveFileDialog2(T('menuExportCsv'), 'csv', `${base}.csv`)
      if (!path) return
      const res = await api.ExportDatabaseCSV(tab.info.id, path)
      if (res.ok) toast(T('csvExportDone'))
      else toast(String(res.error), 'error')
    },
    'keepass:importCsv': async () => {
      if (!tab) return
      const path = await api.OpenFileDialog2(T('menuImportCsv'), 'csv')
      if (!path) return
      modal.set({ kind: 'csvImport', payload: { path } })
    },
    'keepass:save': async () => {
      const { saveActiveDatabase } = await import('../lib/actions')
      saveActiveDatabase()
    },
    'keepass:saveAs': async () => {
      const { saveDatabaseAs } = await import('../lib/actions')
      saveDatabaseAs()
    },
    'keepass:close': async () => {
      const { closeTab } = await import('../lib/actions')
      if (tab) closeTab(tab.info.id)
    },
    'keepass:lock': async () => {
      const { lockAll } = await import('../lib/actions')
      lockAll()
    },
    'keepass:quit': async () => {
      const { quitApp } = await import('../lib/actions')
      quitApp()
    },
    'keepass:databaseSettings': () => modal.set({ kind: 'databaseSettings', payload: {} }),
  }

  function currentSelected() {
    const t2 = currentTab()
    if (!t2 || !t2.selectedEntryId) return null
    return (t2.searchMode ? t2.searchResults : t2.entries).find((x) => x.id === t2.selectedEntryId) ?? null
  }

  function findGroup(node: any, id: string): any {
    if (!node) return null
    if (node.id === id) return node
    for (const c of node.children ?? []) {
      const r = findGroup(c, id)
      if (r) return r
    }
    return null
  }

  function onBus(e: Event) {
    const h = handlers[(e as CustomEvent).type]
    if (h) h()
  }

  const busEvents = [
    'keepass:newEntry', 'keepass:editEntry', 'keepass:newGroup', 'keepass:editGroup',
    'keepass:search', 'keepass:toggleGroups', 'keepass:copyUsername', 'keepass:copyPassword',
    'keepass:copyURL', 'keepass:totpShow', 'keepass:totpSetup', 'keepass:moveToGroup',
    'keepass:emptyBin', 'keepass:sortAZ', 'keepass:sortZA', 'keepass:deleteEntry',
    'keepass:deleteGroup', 'keepass:duplicateEntry', 'keepass:autoType',
    'keepass:importCsv', 'keepass:exportCsv', 'keepass:save', 'keepass:saveAs',
    'keepass:close', 'keepass:lock', 'keepass:quit', 'keepass:databaseSettings',
  ]

  onMount(() => {
    busEvents.forEach((n) => window.addEventListener(n, onBus))
    window.addEventListener('keepass:entryContext', onEntryContext as EventListener)
    window.addEventListener('keepass:groupContext', onGroupContext as EventListener)
    return () => {
      busEvents.forEach((n) => window.removeEventListener(n, onBus))
      window.removeEventListener('keepass:entryContext', onEntryContext as EventListener)
      window.removeEventListener('keepass:groupContext', onGroupContext as EventListener)
    }
  })

  // table keyboard navigation
  function onKeydown(e: KeyboardEvent) {
    if (!tab) return
    if (e.key === 'Delete') {
      window.dispatchEvent(new CustomEvent('keepass:deleteEntry'))
    } else if (e.key === 'Enter' && tab.selectedEntryId) {
      window.dispatchEvent(new CustomEvent('keepass:editEntry'))
    } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      const pool = tab.searchMode ? tab.searchResults : tab.entries
      if (pool.length === 0) return
      const idx = pool.findIndex((x) => x.id === tab.selectedEntryId)
      let next = e.key === 'ArrowDown' ? idx + 1 : idx - 1
      if (next < 0) next = 0
      if (next >= pool.length) next = pool.length - 1
      selectEntry(tab.info.id, pool[next].id)
      e.preventDefault()
    }
  }
</script>

<svelte:window onkeydown={onKeydown} />

{#if tab}
  <div class="main-split">
    {#if showGroups && tab.tree}
      <div class="left-panel">
        <div class="panel-header">{T('menuGroups')}</div>
        <div class="group-tree">
          <GroupTree node={tab.tree} sessionId={tab.info.id} selectedId={tab.selectedGroupId} />
        </div>
      </div>
    {/if}

    <div class="right-panel">
      {#if tab.searchMode}
        <div class="search-banner">
          <span>{T('searchResults')}</span>
          <input
            class="search-input"
            bind:this={searchBox}
            placeholder={T('entrySearchPlaceholder')}
            value={tab.searchQuery}
            oninput={(e) => {
              tabs.update((all) =>
                all.map((x) => (x.info.id === tab.info.id ? { ...x, searchQuery: e.currentTarget.value } : x)),
              )
            }}
            onkeydown={(e) => e.key === 'Escape' && exitSearch()}
          />
          <span class="dim">{tab.searchResults.length}</span>
          <button class="btn" onclick={exitSearch}>✕</button>
        </div>
      {/if}

      {#if tab.searchMode}
        <EntryTable rows={tab.searchResults} sessionId={tab.info.id} selectedEntryId={tab.selectedEntryId} />
      {:else}
        <EntryTable rows={tab.entries} sessionId={tab.info.id} selectedEntryId={tab.selectedEntryId} />
      {/if}

      {#if showPreview}
        <EntryPreview sessionId={tab.info.id} entryId={tab.selectedEntryId} />
      {/if}
    </div>
  </div>

  {#if ctxMenu}
    <ContextMenu
      x={ctxMenu.x}
      y={ctxMenu.y}
      kind={ctxMenu.kind}
      hasSelection={!!tab.selectedEntryId}
      onClose={() => (ctxMenu = null)}
    />
  {/if}
{/if}

<style>
  .panel-header {
    padding: 5px 10px;
    font-size: 11px;
    font-weight: 600;
    color: var(--fg-dim);
    text-transform: uppercase;
    border-bottom: 1px solid var(--border);
    background: var(--bg-alt);
  }
  .search-banner {
    gap: 8px;
  }
  .search-input {
    flex: 1;
    max-width: 340px;
  }
</style>
