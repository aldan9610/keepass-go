<script lang="ts">
  import { get } from 'svelte/store'
  import { modal, t, toast } from '../stores/app'
  import { currentTab, afterMutation } from '../lib/actions'
  import KeePassIcon from '../lib/icons/KeePassIcon.svelte'
  import { ICON_COUNT } from '../lib/icons/iconCount'
  import { emptyGroupInput } from '../lib/types'
  import type { GroupInput } from '../lib/types'
  import * as api from '../../wailsjs/go/main/App'

  const T = $derived(get(t))
  const m = $derived(get(modal))
  const tab = $derived(currentTab())

  let mode: 'new' | 'edit' = $state('new')
  let groupId = $state('')
  let parentGroupId = $state('')
  let form = $state<GroupInput>(emptyGroupInput())
  let activeTab = $state('general')
  let busy = $state(false)

  $effect(() => {
    const p = m.payload ?? {}
    mode = p.mode ?? 'new'
    groupId = p.groupId ?? ''
    parentGroupId = p.parentGroupId ?? tab?.selectedGroupId ?? ''
    activeTab = 'general'
    if (mode === 'edit' && groupId && tab) load()
    else form = emptyGroupInput()
  })

  function findNode(node: any, id: string): any {
    if (!node) return null
    if (node.id === id) return node
    for (const c of node.children ?? []) {
      const r = findNode(c, id)
      if (r) return r
    }
    return null
  }

  async function load() {
    if (!tab || !groupId) return
    const node = findNode(tab.tree, groupId)
    if (!node) return
    form = {
      name: node.name,
      notes: node.notes ?? '',
      iconId: node.iconId,
      customIconUuid: node.customIconUuid ?? '',
      expires: false,
      expiryTime: '',
      autoType: 'inherit',
      searching: 'inherit',
      defaultAutoTypeSequence: '',
    }
  }

  async function save() {
    if (!tab) return
    if (!form.name.trim()) {
      toast(T('fGroupName'), 'error')
      return
    }
    busy = true
    try {
      const res =
        mode === 'new'
          ? await api.CreateGroup(tab.info.id, parentGroupId, form)
          : await api.UpdateGroup(tab.info.id, groupId, form)
      if (res.ok) {
        await afterMutation(tab.info.id)
        modal.set({ kind: null, payload: {} })
      } else toast(String(res.error), 'error')
    } finally {
      busy = false
    }
  }

  function cancel() {
    modal.set({ kind: null, payload: {} })
  }
</script>

<div class="modal-backdrop" onmousedown={cancel}>
  <div class="modal" style="width:520px">
    <div class="modal-header">{T('groupTitle')} — {mode === 'new' ? T('menuNewGroup') : form.name}</div>
    <div class="dlg-tabs">
      <div class="dlg-tab" class:active={activeTab === 'general'} onclick={() => (activeTab = 'general')}>
        {T('tabGeneral')}
      </div>
      <div class="dlg-tab" class:active={activeTab === 'icon'} onclick={() => (activeTab = 'icon')}>
        {T('tabIcon')}
      </div>
    </div>
    <div class="modal-body">
      {#if activeTab === 'general'}
        <div class="form-grid">
          <span class="form-label">{T('fGroupName')}</span>
          <input type="text" bind:value={form.name} />

          <span class="form-label">{T('fNotes')}</span>
          <textarea rows="3" bind:value={form.notes}></textarea>

          <span class="form-label">{T('fAutoTypeSetting')}</span>
          <select bind:value={form.autoType}>
            <option value="inherit">{T('inherit')}</option>
            <option value="enable">{T('enable')}</option>
            <option value="disable">{T('disable')}</option>
          </select>

          <span class="form-label">{T('fSearchSetting')}</span>
          <select bind:value={form.searching}>
            <option value="inherit">{T('inherit')}</option>
            <option value="enable">{T('enable')}</option>
            <option value="disable">{T('disable')}</option>
          </select>
        </div>
      {:else}
        <div class="icon-grid">
          {#each Array(ICON_COUNT) as _, i}
            <button class="icon-cell" class:selected={form.iconId === i} onclick={() => (form.iconId = i)}>
              <KeePassIcon id={i} size={22} />
            </button>
          {/each}
        </div>
      {/if}
    </div>
    <div class="modal-footer">
      <button class="btn" onclick={cancel}>{T('cancel')}</button>
      <button class="btn primary" disabled={busy} onclick={save}>{T('save')}</button>
    </div>
  </div>
</div>

<style>
  .icon-grid {
    display: grid;
    grid-template-columns: repeat(10, 1fr);
    gap: 4px;
    max-height: 300px;
    overflow: auto;
  }
  .icon-cell {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 34px;
    border: 1px solid transparent;
    border-radius: 4px;
    background: transparent;
  }
  .icon-cell:hover {
    background: var(--bg-hover);
    border-color: var(--border);
  }
  .icon-cell.selected {
    background: var(--bg-selected);
  }
</style>
