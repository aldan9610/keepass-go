<script lang="ts">
  import { get } from 'svelte/store'
  import { t, modal, tabs, currentView, toast } from '../stores/app'
  import { openDatabaseDialog } from '../lib/actions'

  let openMenu = $state<string | null>(null)

  const hasTabs = $derived($tabs.length > 0)

  function toggleMenu(name: string) {
    openMenu = openMenu === name ? null : name
  }

  function closeMenus() {
    openMenu = null
  }

  function item(fn: () => void) {
    return () => {
      closeMenus()
      fn()
    }
  }

  const T = $derived($t)
</script>

<div class="menubar" onmouseout={(e) => {
  if (!e.relatedTarget || !(e.relatedTarget as HTMLElement).closest('.menubar')) closeMenus()
}}>
  <div class="menubar-item" class:open={openMenu === 'file'} onmouseover={() => openMenu && (openMenu = 'file')} onclick={() => toggleMenu('file')}>
    {T('menuFile')}
    {#if openMenu === 'file'}
      <div class="dropdown" style="position:absolute; top:100%; left:0">
        <div class="menu-item" onclick={item(() => modal.set({ kind: 'newDatabase', payload: {} }))}>
          <span>{T('menuNewDatabase')}</span><span class="shortcut">Ctrl+N</span>
        </div>
        <div class="menu-item" onclick={item(openDatabaseDialog)}>
          <span>{T('menuOpenDatabase')}</span><span class="shortcut">Ctrl+O</span>
        </div>
        <div class="menu-sep"></div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:save'))) : undefined}>
          <span>{T('menuSaveDatabase')}</span><span class="shortcut">Ctrl+S</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:saveAs'))) : undefined}>
          <span>{T('menuSaveAsDatabase')}</span>
        </div>
        <div class="menu-sep"></div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:close'))) : undefined}>
          <span>{T('menuCloseDatabase')}</span><span class="shortcut">Ctrl+W</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => modal.set({ kind: 'masterKey', payload: {} })) : undefined}>
          <span>{T('menuChangeMasterKey')}</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:databaseSettings'))) : undefined}>
          <span>{T('menuDatabaseSettings')}</span>
        </div>
        <div class="menu-sep"></div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:importCsv'))) : undefined}>
          <span>{T('menuImportCsv')}</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:exportCsv'))) : undefined}>
          <span>{T('menuExportCsv')}</span>
        </div>
        <div class="menu-sep"></div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:lock'))) : undefined}>
          <span>{T('lockDatabases')}</span><span class="shortcut">Ctrl+L</span>
        </div>
        <div class="menu-sep"></div>
        <div class="menu-item" onclick={item(() => window.dispatchEvent(new CustomEvent('keepass:quit')))}>
          <span>{T('menuQuit')}</span><span class="shortcut">Ctrl+Q</span>
        </div>
      </div>
    {/if}
  </div>

  <div class="menubar-item" class:open={openMenu === 'entries'} onmouseover={() => openMenu && (openMenu = 'entries')} onclick={() => toggleMenu('entries')}>
    {T('menuEntries')}
    {#if openMenu === 'entries'}
      <div class="dropdown">
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:newEntry'))) : undefined}>
          <span>{T('menuNewEntry')}</span><span class="shortcut">Ctrl+I</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:editEntry'))) : undefined}>
          <span>{T('menuEditEntry')}</span><span class="shortcut">Ctrl+E</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:deleteEntry'))) : undefined}>
          <span>{T('menuDeleteEntry')}</span><span class="shortcut">Del</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:duplicateEntry'))) : undefined}>
          <span>{T('menuDuplicateEntry')}</span><span class="shortcut">Ctrl+D</span>
        </div>
        <div class="menu-sep"></div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:copyUsername'))) : undefined}>
          <span>{T('menuCopyUsername')}</span><span class="shortcut">Ctrl+B</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:copyPassword'))) : undefined}>
          <span>{T('menuCopyPassword')}</span><span class="shortcut">Ctrl+C</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:copyURL'))) : undefined}>
          <span>{T('menuCopyURL')}</span><span class="shortcut">Ctrl+U</span>
        </div>
        <div class="menu-sep"></div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:totpShow'))) : undefined}>
          <span>{T('menuTOTP')}</span><span class="shortcut">Ctrl+T</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:totpSetup'))) : undefined}>
          <span>{T('menuSetupTOTP')}</span>
        </div>
        <div class="menu-sep"></div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:moveToGroup'))) : undefined}>
          <span>{T('menuMoveToGroup')}</span>
        </div>
      </div>
    {/if}
  </div>

  <div class="menubar-item" class:open={openMenu === 'groups'} onmouseover={() => openMenu && (openMenu = 'groups')} onclick={() => toggleMenu('groups')}>
    {T('menuGroups')}
    {#if openMenu === 'groups'}
      <div class="dropdown">
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:newGroup'))) : undefined}>
          <span>{T('menuNewGroup')}</span><span class="shortcut">Ctrl+G</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:editGroup'))) : undefined}>
          <span>{T('menuEditGroup')}</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:deleteGroup'))) : undefined}>
          <span>{T('menuDeleteGroup')}</span>
        </div>
        <div class="menu-sep"></div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:sortAZ'))) : undefined}>
          <span>{T('menuSortGroupsAZ')}</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:sortZA'))) : undefined}>
          <span>{T('menuSortGroupsZA')}</span>
        </div>
        <div class="menu-sep"></div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => window.dispatchEvent(new CustomEvent('keepass:emptyBin'))) : undefined}>
          <span>{T('menuEmptyRecycleBin')}</span>
        </div>
      </div>
    {/if}
  </div>

  <div class="menubar-item" class:open={openMenu === 'tools'} onmouseover={() => openMenu && (openMenu = 'tools')} onclick={() => toggleMenu('tools')}>
    {T('menuTools')}
    {#if openMenu === 'tools'}
      <div class="dropdown">
        <div class="menu-item" onclick={item(() => modal.set({ kind: 'generator', payload: {} }))}>
          <span>{T('menuPasswordGen')}</span><span class="shortcut">Ctrl+P</span>
        </div>
        <div class="menu-item" onclick={item(() => modal.set({ kind: 'settings', payload: {} }))}>
          <span>{T('menuSettings')}</span>
        </div>
      </div>
    {/if}
  </div>

  <div class="menubar-item" class:open={openMenu === 'reports'} onmouseover={() => openMenu && (openMenu = 'reports')} onclick={() => toggleMenu('reports')}>
    {T('menuReports')}
    {#if openMenu === 'reports'}
      <div class="dropdown">
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => modal.set({ kind: 'reportsHealth', payload: {} })) : undefined}>
          <span>{T('repHealthCheck')}</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => modal.set({ kind: 'reportsHibp', payload: {} })) : undefined}>
          <span>{T('repHibp')}</span>
        </div>
        <div class="menu-item" class:disabled={!hasTabs} onclick={hasTabs ? item(() => modal.set({ kind: 'reportsStats', payload: {} })) : undefined}>
          <span>{T('repStats')}</span>
        </div>
      </div>
    {/if}
  </div>

  <div class="menubar-item" class:open={openMenu === 'help'} onmouseover={() => openMenu && (openMenu = 'help')} onclick={() => toggleMenu('help')}>
    {T('menuHelp')}
    {#if openMenu === 'help'}
      <div class="dropdown">
        <div class="menu-item" onclick={item(() => modal.set({ kind: 'about', payload: {} }))}>
          <span>{T('menuAbout')}</span><span class="shortcut">F1</span>
        </div>
      </div>
    {/if}
  </div>
</div>

<style>
  .menubar-item {
    position: relative;
  }
  .dropdown {
    position: absolute;
    top: 100%;
    left: 0;
  }
</style>
