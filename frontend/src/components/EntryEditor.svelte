<script lang="ts">
  import { get } from 'svelte/store'
  import { modal, t, toast, currentView } from '../stores/app'
  import { currentTab, afterMutation } from '../lib/actions'
  import KeePassIcon from '../lib/icons/KeePassIcon.svelte'
  import { ICON_COUNT } from '../lib/icons/iconCount'
  import { estimateEntropyLocal, strengthClass } from '../lib/entropy'
  import { emptyEntryInput } from '../lib/types'
  import type { EntryInput, EntryDetail, CustomIcon } from '../lib/types'
  import GeneratorDialog from './GeneratorDialog.svelte'
  import * as api from '../../wailsjs/go/main/App'

  const T = $derived($t)
  const m = $derived($modal)
  const tab = $derived(currentTab())

  let mode: 'new' | 'edit' = $state('new')
  let entryId = $state('')
  let groupId = $state('')
  let form = $state<EntryInput>(emptyEntryInput())
  let activeTab = $state('general')
  let showPassword = $state(false)
  let customIcons = $state<CustomIcon[]>([])
  let history = $state<any[]>([])
  let attachments = $state<any[]>([])
  let busy = $state(false)
  let tagsText = $state('')
  let expiryDate = $state('')
  let expiryTime = $state('00:00')

  $effect(() => {
    const p = m.payload ?? {}
    mode = p.mode ?? 'new'
    entryId = p.entryId ?? ''
    groupId = p.groupId ?? (tab?.selectedGroupId ?? '')
    activeTab = 'general'
    showPassword = false
    if (mode === 'edit' && entryId && tab) {
      load()
    } else {
      form = emptyEntryInput()
      attachments = []
      history = []
      tagsText = ''
    }
  })

  async function load() {
    if (!tab || !entryId) return
    const d = (await api.GetEntryDetail(tab.info.id, entryId)) as EntryDetail | null
    if (!d) return
    form = {
      title: d.title,
      username: d.username,
      password: d.password,
      url: d.url,
      notes: d.notes,
      tags: d.tags ?? [],
      iconId: d.iconId,
      customIconUuid: d.customIconUuid ?? '',
      fgColor: d.fgColor ?? '',
      bgColor: d.bgColor ?? '',
      expires: d.expires,
      expiryTime: d.expiryTime ?? '',
      autoTypeEnabled: d.autoTypeEnabled,
      autoTypeSequence: d.autoTypeSequence,
      autoTypeAssociations: d.autoTypeAssociations ?? [],
      attributes: d.attributes ?? [],
      overrideUrl: d.overrideUrl ?? '',
      excludeFromReports: d.excludeFromReports,
    }
    attachments = d.attachments ?? []
    tagsText = form.tags.join('; ')
    if (form.expiryTime) {
      try {
        const dt = new Date(form.expiryTime)
        expiryDate = dt.toISOString().slice(0, 10)
        expiryTime = dt.toTimeString().slice(0, 5)
      } catch {}
    }
    history = (await api.GetHistory(tab.info.id, entryId)) ?? []
  }

  const tabs = $derived([
    { id: 'general', label: T('tabGeneral') },
    { id: 'advanced', label: T('tabAdvanced') },
    { id: 'icon', label: T('tabIcon') },
    { id: 'autotype', label: T('tabAutoType') },
    { id: 'history', label: T('tabHistory') },
  ])

  const strength = $derived(estimateEntropyLocal(form.password))

  function syncExpiry() {
    if (form.expires && expiryDate) {
      form.expiryTime = new Date(`${expiryDate}T${expiryTime || '00:00'}:00`).toISOString()
    } else {
      form.expiryTime = ''
    }
  }

  function parseTags() {
    form.tags = tagsText.split(/[;,]/).map((s) => s.trim()).filter(Boolean)
  }

  // ---------- attachments ----------
  async function addAttachment() {
    if (!tab || !entryId) {
      toast(mode === 'new' ? 'save first' : 'error', 'error')
      return
    }
    const path = await api.OpenFileDialog2(T('fAddAttachment'), '')
    if (!path) return
    // read via Go? There is no ReadFile binding; use attachment dialog flow:
    // The backend needs base64 data. We ask Go to read the file by adding a
    // dedicated method — reuse AddAttachment with a file path variant.
    const res = await (api as any).AddAttachmentFromFile(tab.info.id, entryId, path)
    if (res?.ok) {
      await load()
      toast(T('fAddAttachment'))
    } else {
      toast(String(res?.error ?? 'error'), 'error')
    }
  }

  async function saveAttachment(att: any) {
    if (!tab || !entryId) return
    const path = await api.SaveFileDialog2(T('fSaveAttachment'), 'attachment', att.name)
    if (!path) return
    const res = await api.SaveAttachmentAs(tab.info.id, entryId, att.id, path)
    if (!res.ok) toast(String(res.error), 'error')
  }

  async function removeAttachment(att: any) {
    if (!tab || !entryId) return
    const res = await api.DeleteAttachment(tab.info.id, entryId, att.id)
    if (res.ok) await load()
    else toast(String(res.error), 'error')
  }

  // ---------- attributes ----------
  function addAttr() {
    form.attributes = [...form.attributes, { key: '', value: '', protected: false }]
  }
  function removeAttr(i: number) {
    form.attributes = form.attributes.filter((_, j) => j !== i)
  }

  // ---------- autotype ----------
  function addAssoc() {
    form.autoTypeAssociations = [...form.autoTypeAssociations, { window: '', sequence: '' }]
  }
  function removeAssoc(i: number) {
    form.autoTypeAssociations = form.autoTypeAssociations.filter((_, j) => j !== i)
  }

  // ---------- save ----------
  async function save() {
    if (!tab) return
    parseTags()
    syncExpiry()
    busy = true
    try {
      const res =
        mode === 'new'
          ? await api.CreateEntry(tab.info.id, groupId || tab.selectedGroupId, form)
          : await api.UpdateEntry(tab.info.id, entryId, form)
      if (res.ok) {
        await afterMutation(tab.info.id)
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

  // password generator integration
  let genOpen = $state(false)
  let genValue = $state('')
  function openGenerator() {
    genOpen = true
  }
  function onGenUse(value: string) {
    form.password = value
    genOpen = false
  }

  async function loadCustomIcons() {
    if (!tab) return
    customIcons = ((await api.GetCustomIcons(tab.info.id)) ?? []) as CustomIcon[]
  }

  // upload a custom icon from a local image file (Go reads it by path)
  async function uploadIcon() {
    if (!tab) return
    const path = await api.OpenFileDialog2(T('fUploadIcon'), 'image')
    if (!path) return
    const res = (await (api as any).AddCustomIconFromFile(tab.info.id, path)) as any
    if (res?.ok) {
      form.customIconUuid = res.uuid
      await loadCustomIcons()
      toast(T('fUploadIconOk'))
    } else {
      toast(String(res?.error ?? 'error'), 'error')
    }
  }

  // ---------- history ----------
  async function restoreHistoryItem(h: any) {
    if (!tab || !entryId) return
    const res = (await (api as any).RestoreHistoryItem(tab.info.id, entryId, h.index)) as any
    if (res?.ok) {
      await load()
      toast(T('fHistoryRestored'))
    } else {
      toast(String(res?.error ?? 'error'), 'error')
    }
  }

  async function deleteHistoryItem(h: any) {
    if (!tab || !entryId) return
    const res = (await (api as any).DeleteHistoryItem(tab.info.id, entryId, h.index)) as any
    if (res?.ok) {
      await load()
    } else {
      toast(String(res?.error ?? 'error'), 'error')
    }
  }

  $effect(() => {
    if (activeTab === 'icon') loadCustomIcons()
  })
</script>

<div class="modal-backdrop" onmousedown={cancel}>
  <div class="modal" style="width:640px">
    <div class="modal-header">
      {T('entryTitle')} — {mode === 'new' ? T('menuNewEntry') : form.title}
    </div>
    <div class="dlg-tabs">
      {#each tabs as tb (tb.id)}
        <div class="dlg-tab" class:active={activeTab === tb.id} onclick={() => (activeTab = tb.id)}>
          {tb.label}
        </div>
      {/each}
    </div>

    <div class="modal-body">
      {#if activeTab === 'general'}
        <div class="form-grid">
          <span class="form-label">{T('fTitle')}</span>
          <input type="text" bind:value={form.title} placeholder="Example: Github account" />

          <span class="form-label">{T('fUsername')}</span>
          <input type="text" bind:value={form.username} placeholder="johndoe" />

          <span class="form-label">{T('fPassword')}</span>
          <div class="pw-row">
            <input type={showPassword ? 'text' : 'password'} bind:value={form.password} class="mono" />
            <button class="btn" onclick={() => (showPassword = !showPassword)}>{showPassword ? '🚫' : '👁'}</button>
            <button class="btn" onclick={openGenerator} title={T('passwordGenerator')}>⟳</button>
          </div>
          <span class="form-label"></span>
          <div class="strength-wrap">
            <div class="strength-bar"><div class={strengthClass(strength)} style="width:{Math.min(100, (strength / 128) * 100)}%"></div></div>
            <span class="dim">{strength} bits</span>
          </div>

          <span class="form-label">{T('fURL')}</span>
          <input type="text" bind:value={form.url} placeholder="https://example.com" />

          <span class="form-label">{T('fTags')}</span>
          <input type="text" bind:value={tagsText} onblur={parseTags} onkeyup={() => parseTags()} placeholder="tag1; tag2" />

          <span class="form-label">{T('fNotes')}</span>
          <textarea rows="4" bind:value={form.notes} placeholder="{T('fNotes')}…"></textarea>
        </div>
      {:else if activeTab === 'advanced'}
        <div class="form-grid">
          <span class="form-label">{T('fExpires')}</span>
          <div class="check-row">
            <input type="checkbox" id="expires" bind:checked={form.expires} />
            <label for="expires">{T('fExpires')}</label>
          </div>
          {#if form.expires}
            <span class="form-label">{T('fExpiryTime')}</span>
            <div class="pw-row">
              <input type="date" bind:value={expiryDate} onchange={syncExpiry} />
              <input type="time" bind:value={expiryTime} onchange={syncExpiry} />
            </div>
          {/if}

          <span class="form-label">{T('fCustomAttr')}</span>
          <div class="attrs">
            {#each form.attributes as attr, i}
              <div class="attr-row">
                <input type="text" placeholder={T('fAttrKey')} bind:value={attr.key} />
                <input type="text" placeholder={T('fAttrValue')} bind:value={attr.value} />
                <div class="check-row"><input type="checkbox" bind:checked={attr.protected} title={T('fAttrProtected')} /></div>
                <button class="btn" onclick={() => removeAttr(i)}>✕</button>
              </div>
            {/each}
            <button class="btn" onclick={addAttr}>+ {T('fCustomAttr')}</button>
          </div>

          <span class="form-label">{T('fAttachments')}</span>
          <div class="attrs">
            {#each attachments as att (att.id)}
              <div class="attr-row">
                <span class="att-name">📄 {att.name}</span>
                <span class="dim">{att.size} B</span>
                <button class="btn" onclick={() => saveAttachment(att)}>{T('fSaveAttachment')}</button>
                <button class="btn" onclick={() => removeAttachment(att)}>{T('fRemoveAttachment')}</button>
              </div>
            {/each}
            {#if mode === 'edit'}
              <button class="btn" onclick={addAttachment}>{T('fAddAttachment')}</button>
            {:else}
              <span class="dim">{T('fAddAttachment')} — {T('save')} first</span>
            {/if}
          </div>
        </div>
      {:else if activeTab === 'icon'}
        <div class="icon-grid">
          {#each Array(ICON_COUNT) as _, i}
            <button class="icon-cell" class:selected={form.iconId === i} onclick={() => (form.iconId = i)} title="{i}">
              <KeePassIcon id={i} size={22} />
            </button>
          {/each}
        </div>
        <div style="margin-top:10px; display:flex; align-items:center; gap:8px">
          <button class="btn" onclick={uploadIcon}>+ {T('fUploadIcon')}</button>
          <span class="dim">{T('fUploadIconHint')}</span>
        </div>
        {#if customIcons.length > 0}
          <p class="dim" style="margin-top:10px">{T('fIcon')} (custom):</p>
          <div class="icon-grid">
            {#each customIcons as ci (ci.uuid)}
              <button class="icon-cell" class:selected={form.customIconUuid === ci.uuid} onclick={() => (form.customIconUuid = ci.uuid)}>
                <img src="data:image/png;base64,{ci.data}" width="22" height="22" alt={ci.name ?? ''} />
              </button>
            {/each}
          </div>
        {/if}
      {:else if activeTab === 'autotype'}
        <div class="form-grid">
          <span class="form-label">{T('fAutoTypeEnabled')}</span>
          <div class="check-row">
            <input type="checkbox" id="at" bind:checked={form.autoTypeEnabled} />
            <label for="at">{T('fAutoTypeEnabled')}</label>
          </div>
          <span class="form-label">{T('fDefaultSequence')}</span>
          <input type="text" class="mono" bind:value={form.autoTypeSequence} placeholder="{USERNAME}{TAB}{PASSWORD}{ENTER}" />
        </div>
        <p class="dim" style="margin:12px 0 6px">{T('fAssocWindow')} / {T('fAssocSequence')}:</p>
        <div class="attrs">
          {#each form.autoTypeAssociations as a, i}
            <div class="attr-row">
              <input type="text" placeholder={T('fAssocWindow')} bind:value={a.window} />
              <input type="text" class="mono" placeholder="{USERNAME}{TAB}{PASSWORD}{ENTER}" bind:value={a.sequence} />
              <button class="btn" onclick={() => removeAssoc(i)}>✕</button>
            </div>
          {/each}
          <button class="btn" onclick={addAssoc}>+</button>
        </div>
      {:else if activeTab === 'history'}
        {#if history.length === 0}
          <p class="dim">—</p>
        {:else}
          <table class="entry-table" style="width:100%">
            <thead>
              <tr>
                <th>{T('colTitle')}</th><th>{T('colUsername')}</th><th>{T('colURL')}</th><th>{T('colModified')}</th><th style="width:130px"></th>
              </tr>
            </thead>
            <tbody>
              {#each history as h (h.index)}
                <tr>
                  <td>{h.title}</td><td>{h.username}</td><td>{h.url}</td><td>{h.modified?.slice(0, 10)}</td>
                  <td>
                    <button class="btn" onclick={() => restoreHistoryItem(h)}>{T('fHistoryRestore')}</button>
                    <button class="btn" onclick={() => deleteHistoryItem(h)}>{T('fHistoryDelete')}</button>
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        {/if}
      {/if}
    </div>

    <div class="modal-footer">
      <button class="btn" onclick={cancel}>{T('cancel')}</button>
      <button class="btn primary" disabled={busy} onclick={save}>{T('save')}</button>
    </div>
  </div>
</div>

{#if genOpen}
  <GeneratorDialog embedded onUse={(v) => onGenUse(v)} onClose={() => (genOpen = false)} />
{/if}

<style>
  .pw-row {
    display: flex;
    gap: 6px;
  }
  .pw-row input {
    flex: 1;
  }
  .strength-wrap {
    display: flex;
    align-items: center;
    gap: 8px;
    max-width: 320px;
  }
  .strength-wrap .strength-bar {
    flex: 1;
  }
  .attrs {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .attr-row {
    display: grid;
    grid-template-columns: 1fr 1.4fr 34px 34px;
    gap: 6px;
    align-items: center;
  }
  .att-name {
    font-size: 12.5px;
  }
  .icon-grid {
    display: grid;
    grid-template-columns: repeat(12, 1fr);
    gap: 4px;
    max-height: 260px;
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
