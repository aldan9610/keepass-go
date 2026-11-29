<script lang="ts">
  import { get } from 'svelte/store'
  import { modal, t, settings, toast, tabs, lang, applyThemeNow } from '../stores/app'
  import * as api from '../../wailsjs/go/main/App'
  import type { Settings } from '../lib/types'

  const T = $derived($t)
  let form = $state<Settings>({ ...get(settings) })
  let activeTab = $state('general')
  let busy = $state(false)

  $effect(() => {
    form = { ...get(settings) }
  })

  async function save() {
    busy = true
    try {
      const res = await api.SetSettings(form)
      if (res.ok) {
        settings.set(form)
        // apply language + theme immediately (same path as changeLanguage)
        lang.set(form.language)
        applyThemeNow(form.theme)
        toast(T('ok'))
        modal.set({ kind: null, payload: {} })
      } else toast(String(res.error), 'error')
    } finally {
      busy = false
    }
  }

  function cancel() {
    modal.set({ kind: null, payload: {} })
  }

  const tabsList = $derived([
    { id: 'general', label: T('setTabGeneral') },
    { id: 'security', label: T('setTabSecurity') },
    { id: 'interface', label: T('setTabInterface') },
  ])
</script>

<div class="modal-backdrop" onmousedown={cancel}>
  <div class="modal" style="width:520px">
    <div class="modal-header">{T('settingsTitle')}</div>
    <div class="dlg-tabs">
      {#each tabsList as tb (tb.id)}
        <div class="dlg-tab" class:active={activeTab === tb.id} onclick={() => (activeTab = tb.id)}>
          {tb.label}
        </div>
      {/each}
    </div>
    <div class="modal-body">
      {#if activeTab === 'general'}
        <div class="form-grid">
          <span class="form-label">{T('setLanguage')}</span>
          <select bind:value={form.language}>
            <option value="en">English</option>
            <option value="es">Español</option>
          </select>
          <span class="form-label">{T('setAutoSave')}</span>
          <div class="check-row">
            <input type="checkbox" id="as" bind:checked={form.autoSaveOnExit} />
            <label for="as">{T('setAutoSave')}</label>
          </div>
          <span class="form-label">{T('setAutoSaveOnLock')}</span>
          <div class="check-row">
            <input type="checkbox" id="asl" bind:checked={form.autoSaveOnLock} />
            <label for="asl">{T('setAutoSaveOnLock')}</label>
          </div>
          <span class="form-label">{T('setRememberLastFile')}</span>
          <div class="check-row">
            <input type="checkbox" id="rlf" bind:checked={form.rememberLastFile} />
            <label for="rlf">{T('setRememberLastFile')}</label>
          </div>
          <span class="form-label">{T('setConfirmDelete')}</span>
          <div class="check-row">
            <input type="checkbox" id="cd" bind:checked={form.confirmDelete} />
            <label for="cd">{T('setConfirmDelete')}</label>
          </div>
        </div>
      {:else if activeTab === 'security'}
        <div class="form-grid">
          <span class="form-label">{T('setClipClear')}</span>
          <input type="number" min="0" max="300" bind:value={form.clipClearSeconds} />
          <span class="form-label">{T('setLockOnIdle')}</span>
          <div class="check-row">
            <input type="checkbox" id="lo" bind:checked={form.lockOnIdle} />
            <label for="lo">{T('setLockOnIdle')}</label>
          </div>
          {#if form.lockOnIdle}
            <span class="form-label">{T('setLockIdle')}</span>
            <input type="number" min="10" max="7200" bind:value={form.lockIdleSeconds} />
          {/if}
          <span class="form-label">{T('setHidePasswords')}</span>
          <div class="check-row">
            <input type="checkbox" id="hp" bind:checked={form.hidePasswords} />
            <label for="hp">{T('setHidePasswords')}</label>
          </div>
        </div>
      {:else}
        <div class="form-grid">
          <span class="form-label">{T('setShowGroupPanel')}</span>
          <div class="check-row">
            <input type="checkbox" id="sg" bind:checked={form.showGroupPanel} />
            <label for="sg">{T('setShowGroupPanel')}</label>
          </div>
          <span class="form-label">{T('setShowPreviewPanel')}</span>
          <div class="check-row">
            <input type="checkbox" id="sp" bind:checked={form.showPreviewPanel} />
            <label for="sp">{T('setShowPreviewPanel')}</label>
          </div>
          <span class="form-label">{T('setTheme')}</span>
          <select bind:value={form.theme}>
            <option value="auto">{T('setThemeAuto')}</option>
            <option value="light">{T('setThemeLight')}</option>
            <option value="dark">{T('setThemeDark')}</option>
          </select>
        </div>
      {/if}
    </div>
    <div class="modal-footer">
      <button class="btn" onclick={cancel}>{T('cancel')}</button>
      <button class="btn primary" disabled={busy} onclick={save}>{T('save')}</button>
    </div>
  </div>
</div>
