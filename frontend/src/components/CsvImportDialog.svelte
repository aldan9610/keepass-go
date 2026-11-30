<script lang="ts">
  import { onMount } from 'svelte'
  import { modal, t, toast } from '../stores/app'
  import { currentTab, afterMutation } from '../lib/actions'
  import * as api from '../../wailsjs/go/main/App'

  const T = $derived($t)
  const m = $derived($modal)
  const tab = $derived(currentTab())

  let header = $state<string[]>([])
  let mapping = $state<Record<string, number>>({
    group: -1, title: -1, username: -1, password: -1,
    url: -1, notes: -1, totp: -1, icon: -1,
  })
  let busy = $state(false)
  let error = $state('')

  const fields = [
    { key: 'group', label: 'colGroup' },
    { key: 'title', label: 'colTitle' },
    { key: 'username', label: 'colUsername' },
    { key: 'password', label: 'colPassword' },
    { key: 'url', label: 'colURL' },
    { key: 'notes', label: 'colNotes' },
    { key: 'totp', label: 'menuTOTP' },
    { key: 'icon', label: 'csvFieldIcon' },
  ]

  onMount(async () => {
    const res = await api.ParseCSVHeader(m.payload?.path ?? '')
    if (!res.ok) {
      error = String(res.error)
      return
    }
    header = res.header ?? []
    if (res.mapping) mapping = { ...mapping, ...(res.mapping as Record<string, number>) }
  })

  async function doImport() {
    if (!tab) return
    busy = true
    try {
      const res = await api.ImportDatabaseCSV(tab.info.id, m.payload?.path ?? '', mapping as any)
      if (res.ok) {
        const r = (res as any).result ?? { created: 0, errors: [] }
        await afterMutation(tab.info.id)
        toast(`${T('csvImportDone')} ${r.created}`)
        if (Array.isArray(r.errors) && r.errors.length > 0) {
          toast(String(r.errors[0]), 'error')
        }
        modal.set({ kind: null, payload: {} })
      } else {
        toast(String(res.error), 'error')
      }
    } finally {
      busy = false
    }
  }

  function cancel() {
    modal.set({ kind: null, payload: {} })
  }
</script>

<div class="modal-backdrop" onmousedown={cancel}>
  <div class="modal" style="width:460px">
    <div class="modal-header">{T('csvImportTitle')}</div>
    <div class="modal-body">
      {#if error}
        <div class="dim">{error}</div>
      {:else}
        <div class="mapping-grid">
          {#each fields as f (f.key)}
            <label class="map-label" for="map-{f.key}">{T(f.label)}</label>
            <select id="map-{f.key}" bind:value={mapping[f.key]}>
              <option value={-1}>{T('csvColumnNone')}</option>
              {#each header as col, i (i)}
                <option value={i}>{col}</option>
              {/each}
            </select>
          {/each}
        </div>
        <div class="dim hint">{header.length} col · {T('csvImportHint')}</div>
      {/if}
    </div>
    <div class="modal-footer">
      <button class="btn" onclick={cancel}>{T('cancel')}</button>
      <button class="btn primary" disabled={busy || !!error} onclick={doImport}>{T('ok')}</button>
    </div>
  </div>
</div>

<style>
  .mapping-grid {
    display: grid;
    grid-template-columns: 110px 1fr;
    gap: 6px 10px;
    align-items: center;
    margin-bottom: 8px;
  }
  .map-label {
    font-size: 12px;
    color: var(--fg-dim);
  }
  .hint {
    font-size: 11px;
  }
</style>
