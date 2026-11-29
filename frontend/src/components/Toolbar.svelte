<script lang="ts">
  import { get } from 'svelte/store'
  import { t, modal, tabs, activeTabId } from '../stores/app'
  import { openDatabaseDialog, currentTab, saveActiveDatabase } from '../lib/actions'
  import type { EntryRow } from '../lib/types'

  const T = $derived(get(t))
  const hasTabs = $derived(get(tabs).length > 0)
  const tab = $derived(
    get(tabs).find((x) => x.info.id === get(activeTabId)) ?? null,
  )

  function emit(name: string) {
    window.dispatchEvent(new CustomEvent(name))
  }

  function tabClick(id: string) {
    activeTabId.set(id)
  }

  async function tabClose(e: Event, id: string) {
    e.stopPropagation()
    const { closeTab } = await import('../lib/actions')
    closeTab(id)
  }

  const selectedEntry: EntryRow | null = $derived(
    tab && tab.selectedEntryId
      ? (tab.searchMode ? tab.searchResults : tab.entries).find((x) => x.id === tab.selectedEntryId) ?? null
      : null,
  )
</script>

<div class="toolbar">
  <!-- tabs area (KeePassXC keeps tabs at the top of the database area) -->
  {#if hasTabs}
    <div class="db-tabs">
      {#each get(tabs) as x (x.info.id)}
        <div
          class="db-tab"
          class:active={x.info.id === get(activeTabId)}
          onclick={() => tabClick(x.info.id)}
        >
          <span class="db-tab-name">{x.info.fileName}{x.info.dirty ? ' •' : ''}</span>
          <span class="db-tab-close" onclick={(e) => tabClose(e, x.info.id)}>×</span>
        </div>
      {/each}
    </div>
    <div class="tool-sep"></div>
  {/if}

  <button class="tool-btn" title={T('menuNewDatabase')} onclick={() => modal.set({ kind: 'newDatabase', payload: {} })}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M4 6h7l2 2h7v11H4z M14 13h4 M16 11v4"/></svg>
  </button>
  <button class="tool-btn" title={T('menuOpenDatabase')} onclick={openDatabaseDialog}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M3 6h7l2 2h9v10H3z"/></svg>
  </button>
  <button class="tool-btn" title={T('menuSaveDatabase')} disabled={!hasTabs} onclick={saveActiveDatabase}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M5 3h11l3 3v15H5z M8 3v5h7V3 M8 13h8v8H8z"/></svg>
  </button>

  <div class="tool-sep"></div>

  <button class="tool-btn" title={T('menuNewEntry')} disabled={!hasTabs} onclick={() => emit('keepass:newEntry')}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 4v16 M4 12h16"/></svg>
  </button>
  <button class="tool-btn" title={T('menuNewGroup')} disabled={!hasTabs} onclick={() => emit('keepass:newGroup')}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M3 6h6l2 2h10v11H3z M12 11v6 M9 14h6"/></svg>
  </button>
  <button class="tool-btn" title={T('menuEditEntry')} disabled={!selectedEntry} onclick={() => emit('keepass:editEntry')}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M4 20h4L20 8l-4-4L4 16v4z M13 7l4 4"/></svg>
  </button>
  <button class="tool-btn" title={T('menuDeleteEntry')} disabled={!selectedEntry} onclick={() => emit('keepass:deleteEntry')}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M5 7h14 M9 7V4h6v3 M7 7l1 13h8l1-13 M10 11v6 M14 11v6"/></svg>
  </button>

  <div class="tool-sep"></div>

  <button class="tool-btn" title={T('menuCopyUsername')} disabled={!selectedEntry} onclick={() => emit('keepass:copyUsername')}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 3a4 4 0 100 8 4 4 0 000-8z M5 21a7 7 0 0114 0"/></svg>
  </button>
  <button class="tool-btn" title={T('menuCopyPassword')} disabled={!selectedEntry} onclick={() => emit('keepass:copyPassword')}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M8 12a4 4 0 100 8 4 4 0 000-8z M12 14l8-8 M14 6l4 4"/></svg>
  </button>
  <button class="tool-btn" title={T('menuCopyURL')} disabled={!selectedEntry} onclick={() => emit('keepass:copyURL')}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M10 14a4 4 0 005.7 0l3-3a4 4 0 00-5.7-5.7l-1.5 1.5 M14 10a4 4 0 00-5.7 0l-3 3a4 4 0 005.7 5.7l1.5-1.5"/></svg>
  </button>

  <div class="tool-sep"></div>

  <button class="tool-btn" title={T('menuTOTP')} disabled={!selectedEntry} onclick={() => emit('keepass:totpShow')}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 3"/></svg>
  </button>

  <div class="tool-spacer"></div>

  <button class="tool-btn" title={T('menuSettings')} onclick={() => modal.set({ kind: 'settings', payload: {} })}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="3"/><path d="M12 2v3 M12 19v3 M2 12h3 M19 12h3 M4.9 4.9l2.2 2.2 M16.9 16.9l2.1 2.1 M19.1 4.9l-2.2 2.2 M7.1 16.9l-2.2 2.1"/></svg>
  </button>
  <button class="tool-btn" title={T('passwordGenerator')} onclick={() => modal.set({ kind: 'generator', payload: {} })}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M5 11h3l2-6 4 14 2-8h3"/></svg>
  </button>
  <button class="tool-btn" title={T('lockDatabases')} disabled={!hasTabs} onclick={() => emit('keepass:lock')}>
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="5" y="10" width="14" height="10" rx="2"/><path d="M8 10V7a4 4 0 018 0v3"/></svg>
  </button>
</div>

<style>
  .db-tabs {
    display: flex;
    align-items: center;
    gap: 2px;
    max-width: 46%;
    overflow: hidden;
  }

  .db-tab {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 26px;
    padding: 0 8px;
    border: 1px solid var(--border);
    border-radius: 5px 5px 0 0;
    background: var(--bg-alt);
    font-size: 12px;
    max-width: 190px;
    white-space: nowrap;
  }

  .db-tab.active {
    background: var(--bg-base);
    border-bottom-color: var(--bg-base);
    font-weight: 600;
  }

  .db-tab-name {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .db-tab-close {
    padding: 0 2px;
    border-radius: 3px;
    color: var(--fg-dim);
  }

  .db-tab-close:hover {
    background: var(--danger);
    color: #fff;
  }
</style>
