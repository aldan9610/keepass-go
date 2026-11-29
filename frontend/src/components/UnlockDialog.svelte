<script lang="ts">
  import { get } from 'svelte/store'
  import { modal, t, toast, currentView } from '../stores/app'
  import { openDatabaseWithCredentials } from '../lib/actions'
  import * as api from '../../wailsjs/go/main/App'

  const T = $derived(get(t))
  const m = $derived(get(modal))

  let path = $state('')
  let password = $state('')
  let keyFile = $state('')
  let busy = $state(false)
  let error = $state('')

  $effect(() => {
    path = m.payload?.path ?? ''
    keyFile = m.payload?.keyFile ?? ''
    password = ''
    error = ''
  })

  async function browse() {
    const p = await api.OpenFileDialog2(T('unlockFile'), 'kdbx')
    if (p) path = p
  }

  async function browseKey() {
    const p = await api.OpenFileDialog2(T('unlockKeyFile'), 'keyfile')
    if (p) keyFile = p
  }

  async function unlock() {
    if (!path || busy) return
    busy = true
    error = ''
    try {
      const err = await openDatabaseWithCredentials(path, password, keyFile)
      if (err) {
        error = err
      } else {
        modal.set({ kind: null, payload: {} })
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
  <div class="modal" style="width:460px" onkeydown={(e) => e.key === 'Enter' && unlock()}>
    <div class="modal-header">
      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="5" y="10" width="14" height="10" rx="2"/><path d="M8 10V7a4 4 0 018 0v3"/></svg>
      {T('unlockTitle')}
    </div>
    <div class="modal-body">
      <div class="form-grid">
        <span class="form-label">{T('unlockFile')}</span>
        <div class="row">
          <input type="text" readonly value={path} />
          <button class="btn" onclick={browse}>…</button>
        </div>
        <span class="form-label">{T('unlockPassword')}</span>
        <input type="password" bind:value={password} class="mono" autofocus />
        <span class="form-label">{T('unlockKeyFile')}</span>
        <div class="row">
          <input type="text" bind:value={keyFile} placeholder="—" />
          <button class="btn" onclick={browseKey}>…</button>
        </div>
      </div>
      {#if error}
        <p class="error-text" style="margin-top:10px">{error}</p>
      {/if}
    </div>
    <div class="modal-footer">
      <button class="btn" onclick={cancel}>{T('cancel')}</button>
      <button class="btn primary" disabled={busy || !path} onclick={unlock}>{T('ok')}</button>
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
