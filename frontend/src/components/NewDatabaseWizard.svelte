<script lang="ts">
  import { get } from 'svelte/store'
  import { modal, t, toast } from '../stores/app'
  import { addTab } from '../lib/actions'
  import * as api from '../../wailsjs/go/main/App'

  const T = $derived($t)

  let step = $state(1)
  let path = $state('')
  let name = $state('')
  let description = $state('')
  let password = $state('')
  let password2 = $state('')
  let keyFile = $state('')
  let version = $state(41)
  let busy = $state(false)

  // KDF calibration (transform-time slider, KeePassXC style)
  let targetMs = $state(600)
  let memoryMiB = $state(64)
  let calibrating = $state(false)
  let calibrated = $state<{ iterations: number; memoryKB: number; parallelism: number } | null>(null)

  async function calibrate() {
    calibrating = true
    try {
      const res = (await (api as any).CalibrateKdf(targetMs, memoryMiB, 2)) as any
      if (res?.ok) {
        calibrated = {
          iterations: res.iterations,
          memoryKB: res.memoryKB,
          parallelism: res.parallelism,
        }
      } else {
        toast(String(res?.error ?? 'error'), 'error')
      }
    } finally {
      calibrating = false
    }
  }

  async function pickPath() {
    const p = await api.SaveFileDialog2(T('wizardTitle'), 'kdbx', 'NewDatabase.kdbx')
    if (p) path = p
  }

  async function pickKeyFile() {
    const p = await api.OpenFileDialog2(T('wizardKeyFile'), 'keyfile')
    if (p) keyFile = p
  }

  async function finish() {
    if (!password && !keyFile) {
      toast(T('wizardPasswordEmpty'), 'error')
      return
    }
    if (password && password !== password2) {
      toast(T('wizardPasswordMismatch'), 'error')
      return
    }
    if (!path) {
      await pickPath()
      if (!path) return
    }
    busy = true
    try {
      const useKdf = calibrated && version >= 40
      const res = useKdf
        ? await (api as any).CreateDatabaseWithKdf(
            path, password, keyFile, version, name, description,
            calibrated!.iterations, calibrated!.memoryKB, calibrated!.parallelism,
          )
        : await api.CreateDatabase(path, password, keyFile, version, name, description)
      if (res.ok) {
        addTab(res.info as any, res.tree as any)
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
  <div class="modal" style="width:560px">
    <div class="modal-header">{T('wizardTitle')}</div>

    <div class="dlg-tabs">
      <div class="dlg-tab" class:active={step === 1} onclick={() => (step = 1)}>{T('wizardTabGeneral')}</div>
      <div class="dlg-tab" class:active={step === 2} onclick={() => (step = 2)}>{T('wizardTabSecurity')}</div>
      <div class="dlg-tab" class:active={step === 3} onclick={() => (step = 3)}>{T('wizardTabMetadata')}</div>
    </div>

    <div class="modal-body">
      {#if step === 1}
        <div class="form-grid">
          <span class="form-label">{T('unlockFile')}</span>
          <div class="row">
            <input type="text" bind:value={path} placeholder="/path/database.kdbx" />
            <button class="btn" onclick={pickPath}>…</button>
          </div>
          <span class="form-label">{T('wizardName')}</span>
          <input type="text" bind:value={name} />
          <span class="form-label">{T('wizardDescription')}</span>
          <textarea rows="3" bind:value={description}></textarea>
        </div>
      {:else if step === 2}
        <div class="form-grid">
          <span class="form-label">{T('wizardPassword')}</span>
          <input type="password" bind:value={password} class="mono" />
          <span class="form-label">{T('wizardPassword2')}</span>
          <input type="password" bind:value={password2} class="mono" />
          <span class="form-label">{T('wizardKeyFile')}</span>
          <div class="row">
            <input type="text" bind:value={keyFile} placeholder={T('wizardNoKeyFile')} />
            <button class="btn" onclick={pickKeyFile}>{T('wizardKeyFileBrowse')}</button>
          </div>
          <span class="form-label">{T('wizardVersion')}</span>
          <select bind:value={version}>
            <option value={41}>KDBX 4.1</option>
            <option value={40}>KDBX 4.0</option>
            <option value={31}>KDBX 3.1</option>
          </select>
          {#if version >= 40}
            <span class="form-label">{T('kdfTransformTime')}</span>
            <div class="row">
              <input type="range" min="100" max="2000" step="50" bind:value={targetMs} oninput={calibrate} />
              <span class="dim" style="align-self:center; min-width:56px">{targetMs} ms</span>
            </div>
            <span class="form-label">{T('kdfMemory')}</span>
            <div class="row">
              <input type="number" min="1" max="2048" bind:value={memoryMiB} onchange={calibrate} />
              <span class="dim" style="align-self:center">MiB</span>
            </div>
            {#if calibrating}
              <p class="dim" style="grid-column:1/-1">{T('kdfCalibrating')}</p>
            {:else if calibrated}
              <p class="dim" style="grid-column:1/-1">
                {T('kdfCalibrated')}: Argon2d · {calibrated.iterations} {T('kdfIterations').toLowerCase()} ·
                {Math.round(calibrated.memoryKB / 1024)} MiB · {calibrated.parallelism}× {T('kdfParallelism').toLowerCase()}
              </p>
            {/if}
          {/if}
        </div>
        {#if version < 40}
          <p class="dim" style="margin-top:12px">{T('wizardDecryption')}</p>
        {:else}
          <p class="dim" style="margin-top:12px">{T('kdfCalibrateHint')}</p>
        {/if}
      {:else}
        <div class="form-grid">
          <span class="form-label">{T('wizardName')}</span>
          <input type="text" bind:value={name} />
          <span class="form-label">{T('wizardDescription')}</span>
          <textarea rows="3" bind:value={description}></textarea>
        </div>
      {/if}
    </div>

    <div class="modal-footer">
      <button class="btn" onclick={cancel}>{T('cancel')}</button>
      {#if step > 1}
        <button class="btn" onclick={() => (step -= 1)}>←</button>
      {/if}
      {#if step < 3}
        <button class="btn primary" onclick={() => (step += 1)}>{T('ok')} →</button>
      {:else}
        <button class="btn primary" disabled={busy} onclick={finish}>{T('createDatabase')}</button>
      {/if}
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
