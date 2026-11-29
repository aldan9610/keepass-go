<script lang="ts">
  import { get } from 'svelte/store'
  import { modal, t, toast } from '../stores/app'
  import { currentTab } from '../lib/actions'
  import * as api from '../../wailsjs/go/main/App'

  const T = $derived(get(t))
  const tab = $derived(currentTab())

  let password = $state('')
  let password2 = $state('')
  let keyFile = $state('')
  let busy = $state(false)

  async function pickKeyFile() {
    const p = await api.OpenFileDialog2(T('wizardKeyFile'), 'keyfile')
    if (p) keyFile = p
  }

  async function apply() {
    if (!tab) return
    if (password && password !== password2) {
      toast(T('wizardPasswordMismatch'), 'error')
      return
    }
    if (!password && !keyFile) {
      toast(T('wizardPasswordEmpty'), 'error')
      return
    }
    busy = true
    try {
      const res = await api.ChangeDatabaseCredentials(tab.info.id, password, keyFile)
      if (res.ok) {
        // credentials apply on next save; KeePassXC asks to save immediately
        const saveRes = await api.SaveDatabase(tab.info.id)
        if (saveRes.ok) {
          toast(T('menuSaveDatabase'))
          modal.set({ kind: null, payload: {} })
        } else {
          toast(String(saveRes.error), 'error')
        }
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
  <div class="modal" style="width:440px">
    <div class="modal-header">{T('menuChangeMasterKey')}</div>
    <div class="modal-body">
      <div class="form-grid">
        <span class="form-label">{T('wizardPassword')}</span>
        <input type="password" class="mono" bind:value={password} />
        <span class="form-label">{T('wizardPassword2')}</span>
        <input type="password" class="mono" bind:value={password2} />
        <span class="form-label">{T('wizardKeyFile')}</span>
        <div class="row">
          <input type="text" bind:value={keyFile} placeholder="—" />
          <button class="btn" onclick={pickKeyFile}>…</button>
        </div>
      </div>
      <p class="dim" style="margin-top:10px">{T('menuSaveDatabase')}</p>
    </div>
    <div class="modal-footer">
      <button class="btn" onclick={cancel}>{T('cancel')}</button>
      <button class="btn primary" disabled={busy} onclick={apply}>{T('ok')}</button>
    </div>
  </div>
</div>

<style>
  .row {
    display: flex;
    gap: 6px;
  }
  .row input {
    flex: 1;
  }
</style>
