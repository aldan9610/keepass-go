<script lang="ts">

  import { get } from 'svelte/store'
  import { t } from '../stores/app'
  let { x, y, kind, hasSelection, onClose } = $props()
  const T = $derived($t)

  const items = $derived(
    kind === 'entry'
      ? [
          { label: T('menuEditEntry'), event: 'keepass:editEntry', enabled: hasSelection },
          { label: T('menuDeleteEntry'), event: 'keepass:deleteEntry', enabled: hasSelection },
          { label: T('menuDuplicateEntry'), event: 'keepass:duplicateEntry', enabled: hasSelection },
          { sep: true },
          { label: T('menuCopyUsername'), event: 'keepass:copyUsername', enabled: hasSelection },
          { label: T('menuCopyPassword'), event: 'keepass:copyPassword', enabled: hasSelection },
          { label: T('menuCopyURL'), event: 'keepass:copyURL', enabled: hasSelection },
          { label: T('menuAutoType'), event: 'keepass:autoType', enabled: hasSelection },
          { sep: true },
          { label: T('menuTOTP'), event: 'keepass:totpShow', enabled: hasSelection },
          { label: T('menuSetupTOTP'), event: 'keepass:totpSetup', enabled: hasSelection },
          { sep: true },
          { label: T('menuMoveToGroup'), event: 'keepass:moveToGroup', enabled: hasSelection },
        ]
      : [
          { label: T('menuNewEntry'), event: 'keepass:newEntry', enabled: true },
          { label: T('menuNewGroup'), event: 'keepass:newGroup', enabled: true },
          { sep: true },
          { label: T('menuEditGroup'), event: 'keepass:editGroup', enabled: true },
          { label: T('menuDeleteGroup'), event: 'keepass:deleteGroup', enabled: true },
          { sep: true },
          { label: T('menuSortGroupsAZ'), event: 'keepass:sortAZ', enabled: true },
          { label: T('menuSortGroupsZA'), event: 'keepass:sortZA', enabled: true },
        ],
  )

  function fire(ev: string) {
    window.dispatchEvent(new CustomEvent(ev))
    onClose()
  }
</script>

<div class="ctx-backdrop" onclick={onClose} oncontextmenu={(e) => { e.preventDefault(); onClose }}>
  <div class="ctx-menu" style="left:{Math.min(x, window.innerWidth - 240)}px; top:{Math.min(y, window.innerHeight - 340)}px">
    {#each items as it, i (i)}
      {#if it.sep}
        <div class="menu-sep"></div>
      {:else}
        <div class="menu-item" class:disabled={!it.enabled} onclick={() => it.enabled && fire(it.event!)}>
          {it.label}
        </div>
      {/if}
    {/each}
  </div>
</div>

<style>
  .ctx-backdrop {
    position: fixed;
    inset: 0;
    z-index: 400;
  }
  .ctx-menu {
    position: fixed;
    min-width: 220px;
    background: var(--bg-base);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    box-shadow: 0 6px 18px var(--shadow);
    padding: 5px;
  }
</style>
