<script lang="ts">

  import { get } from 'svelte/store'
  import { t, selectEntry, settings } from '../stores/app'
  import KeePassIcon from '../lib/icons/KeePassIcon.svelte'
  import type { EntryRow } from '../lib/types'

  let { rows, sessionId, selectedEntryId } = $props()
  const T = $derived($t)
  const hide = $derived($settings.hidePasswords)

  // sortable columns (KeePassXC defaults: Group, Title, Username, Password, URL, Notes, Expires, Modified, ...)
  let sortKey = $state<string>('')
  let sortDesc = $state(false)

  const columns = $derived([
    { key: 'groupPath', label: T('colGroup'), width: '140px' },
    { key: 'title', label: T('colTitle'), width: '200px' },
    { key: 'username', label: T('colUsername'), width: '160px' },
    { key: 'password', label: T('colPassword'), width: '140px' },
    { key: 'url', label: T('colURL'), width: '180px' },
    { key: 'notes', label: T('colNotes'), width: '220px' },
    { key: 'expiryTime', label: T('colExpires'), width: '130px' },
    { key: 'modified', label: T('colModified'), width: '130px' },
    { key: 'attachments', label: T('colAttachments'), width: '70px' },
  ])

  const sortedRows = $derived.by(() => {
    if (!sortKey) return rows
    const arr = [...rows]
    const val = (r: EntryRow): string | number => {
      switch (sortKey) {
        case 'attachments':
          return r.hasAttachments ? 1 : 0
        case 'expiryTime':
          return r.expiryTime ?? ''
        default:
          return (r as any)[sortKey] ?? ''
      }
    }
    arr.sort((a, b) => {
      const va = val(a)
      const vb = val(b)
      const cmp = typeof va === 'number' && typeof vb === 'number'
        ? va - vb
        : String(va).localeCompare(String(vb), undefined, { sensitivity: 'base' })
      return sortDesc ? -cmp : cmp
    })
    return arr
  })

  function sortBy(key: string) {
    if (sortKey === key) {
      sortDesc = !sortDesc
    } else {
      sortKey = key
      sortDesc = false
    }
  }

  function fmtDate(s?: string): string {
    if (!s) return ''
    try {
      const d = new Date(s)
      return d.toLocaleDateString()
    } catch {
      return s
    }
  }

  function onRowClick(e: MouseEvent, row: EntryRow) {
    selectEntry(sessionId, row.id)
  }

  function onRowDblClick(row: EntryRow) {
    selectEntry(sessionId, row.id)
    window.dispatchEvent(new CustomEvent('keepass:editEntry'))
  }

  function onRowContext(e: MouseEvent, row: EntryRow) {
    e.preventDefault()
    selectEntry(sessionId, row.id)
    window.dispatchEvent(
      new CustomEvent('keepass:entryContext', { detail: { x: e.clientX, y: e.clientY } }),
    )
  }

  function onRowDragStart(e: DragEvent, row: EntryRow) {
    e.dataTransfer?.setData('application/x-keepass-entry', row.id)
    if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move'
  }
</script>

<div class="entry-table-wrap">
  <table class="entry-table">
    <thead>
      <tr>
        <th style="width:34px"></th>
        {#each columns as col (col.key)}
          <th style="width:{col.width}" onclick={() => sortBy(col.key)} title={col.label}>
            {col.label}
            {#if sortKey === col.key}<span class="sort-ind">{sortDesc ? ' ▾' : ' ▴'}</span>{/if}
          </th>
        {/each}
      </tr>
    </thead>
    <tbody>
      {#each sortedRows as row (row.id)}
        <tr
          class:selected={selectedEntryId === row.id}
          class:expired={row.expired}
          draggable="true"
          ondragstart={(e) => onRowDragStart(e, row)}
          onclick={(e) => onRowClick(e, row)}
          ondblclick={() => onRowDblClick(row)}
          oncontextmenu={(e) => onRowContext(e, row)}
        >
          <td><KeePassIcon id={row.iconId} size={15} /></td>
          <td title={row.groupPath}>{row.groupPath}</td>
          <td title={row.title}>
            {row.title}{row.hasTotp ? ' ⏱' : ''}
          </td>
          <td title={row.username}>{row.username}</td>
          <td class="mono">{hide ? '••••••••' : row.password}</td>
          <td title={row.url}>{row.url}</td>
          <td title={row.notes} class="dim">{row.notes?.slice(0, 60)}</td>
          <td>{row.expires ? fmtDate(row.expiryTime) : ''}</td>
          <td>{fmtDate(row.modified)}</td>
          <td class="dim">{row.hasAttachments ? '📎' : ''}</td>
        </tr>
      {/each}
      {#if rows.length === 0}
        <tr><td colspan={columns.length + 1} class="dim empty-row">—</td></tr>
      {/if}
    </tbody>
  </table>
</div>

<style>
  th {
    cursor: default;
  }
  .sort-ind {
    color: var(--accent);
  }
  .empty-row {
    text-align: center;
    height: 60px;
  }
</style>
