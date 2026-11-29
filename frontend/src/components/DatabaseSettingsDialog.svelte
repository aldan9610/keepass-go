<script lang="ts">
  import { get } from 'svelte/store'
  import { modal, t, toast, tabs } from '../stores/app'
  import { currentTab, afterMutation } from '../lib/actions'
  import * as api from '../../wailsjs/go/main/App'

  const T = $derived($t)
  const tab = $derived(currentTab())

  let activeTab = $state('general')
  let busy = $state(false)

  // general tab
  let name = $state('')
  let description = $state('')
  let recycleBinEnabled = $state(true)
  let historyMaxItems = $state(10)
  let historyMaxSize = $state(6291456)

  // security tab (KDF)
  let kdfAlgorithm = $state('')
  let kdfIterations = $state(0)
  let kdfMemoryKB = $state(0)
  let kdfParallelism = $state(0)
  let calibrating = $state(false)
  let targetMs = $state(600)
  let memoryMiB = $state(64)

  $effect(() => {
    if (tab) load()
  })

  async function load() {
    if (!tab) return
    const info = tab.info
    name = info.name || info.fileName
    description = info.description || ''
    recycleBinEnabled = info.recycleBinEnabled
    historyMaxItems = 10
    historyMaxSize = 6291456
    // best-effort metadata defaults from the file itself
    try {
      const res = (await api.GetKdfInfo(tab.info.id)) as any
      if (res?.ok) {
        kdfAlgorithm = res.algorithm
        kdfIterations = res.iterations
        kdfMemoryKB = res.memoryKB
        kdfParallelism = res.parallelism
      }
    } catch {
      /* KDBX 3.1 has no KdfParameters */
    }
  }

  async function calibrate() {
    if (!tab || calibrating) return
    calibrating = true
    try {
      const res = (await api.CalibrateKdf(targetMs, memoryMiB, 2)) as any
      if (res?.ok) {
        kdfIterations = res.iterations
        kdfMemoryKB = res.memoryKB
        kdfParallelism = res.parallelism
        toast(T('kdfCalibrated'))
      } else {
        toast(String(res?.error ?? 'error'), 'error')
      }
    } finally {
      calibrating = false
    }
  }

  async function save() {
    if (!tab) return
    busy = true
    try {
      const res = (await api.UpdateDatabaseSettings(tab.info.id, {
        name,
        description,
        recycleBinEnabled,
        historyMaxItems,
        historyMaxSize,
      })) as any
      if (!res.ok) {
        toast(String(res.error), 'error')
        return
      }
      if (res.info) {
        tabs.update((all) =>
          all.map((x) => (x.info.id === tab.info.id ? { ...x, info: res.info } : x)),
        )
      }
      if (kdfIterations > 0 && kdfMemoryKB > 0 && kdfParallelism > 0) {
        const kres = (await api.SetKdfParams(tab.info.id, kdfIterations, kdfMemoryKB, kdfParallelism)) as any
        if (!kres.ok) toast(String(kres.error), 'error')
      }
      markDirtyManually()
      toast(T('ok'))
      modal.set({ kind: null, payload: {} })
    } finally {
      busy = false
    }
  }

  function markDirtyManually() {
    if (!tab) return
    tabs.update((all) =>
      all.map((x) => (x.info.id === tab.info.id ? { ...x, info: { ...x.info, dirty: true } } : x)),
    )
  }

  function cancel() {
    modal.set({ kind: null, payload: {} })
  }

  const tabsList = $derived([
    { id: 'general', label: T('tabGeneral') },
    { id: 'security', label: T('setTabSecurity') },
  ])
</script>

<div class="modal-backdrop" onmousedown={cancel}>
  <div class="modal" style="width:520px">
    <div class="modal-header">{T('dbSettingsTitle')}</div>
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
          <span class="form-label">{T('wizardName')}</span>
          <input type="text" bind:value={name} />
          <span class="form-label">{T('wizardDescription')}</span>
          <textarea rows="3" bind:value={description}></textarea>
          <span class="form-label">{T('dbRecycleBin')}</span>
          <div class="check-row">
            <input type="checkbox" id="rb" bind:checked={recycleBinEnabled} />
            <label for="rb">{T('dbRecycleBinEnabled')}</label>
          </div>
          <span class="form-label">{T('dbHistoryMaxItems')}</span>
          <input type="number" min="1" max="100" bind:value={historyMaxItems} />
          <span class="form-label">{T('dbHistoryMaxSize')}</span>
          <input type="number" min="1" step="1048576" bind:value={historyMaxSize} />
        </div>
      {:else}
        <div class="form-grid">
          <span class="form-label">{T('kdfAlgorithm')}</span>
          <input type="text" value={kdfAlgorithm || '—'} readonly />
          {#if kdfAlgorithm === 'Argon2d'}
            <span class="form-label">{T('kdfIterations')}</span>
            <input type="number" min="1" bind:value={kdfIterations} />
            <span class="form-label">{T('kdfMemory')}</span>
            <div class="row">
              <input type="number" min="1" max="2048" bind:value={memoryMiB} />
              <span class="dim" style="align-self:center">MiB</span>
            </div>
            <span class="form-label">{T('kdfParallelism')}</span>
            <input type="number" min="1" max="8" bind:value={kdfParallelism} />
            <span class="form-label">{T('kdfTransformTime')}</span>
            <div class="row">
              <input type="range" min="100" max="2000" step="50" bind:value={targetMs} />
              <span class="dim" style="align-self:center; min-width:56px">{targetMs} ms</span>
              <button class="btn" disabled={calibrating} onclick={calibrate}>
                {calibrating ? '…' : T('kdfCalibrate')}
              </button>
            </div>
            <p class="dim" style="margin-top:10px">{T('kdfCalibrateHint')}</p>
          {:else if kdfAlgorithm === 'AES-KDF'}
            <span class="form-label">{T('kdfRounds')}</span>
            <input type="number" min="10000" step="10000" bind:value={kdfIterations} />
          {:else}
            <p class="dim">{T('kdfUnavailable')}</p>
          {/if}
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
  .row {
    display: flex;
    gap: 6px;
  }
  .row input[type='number'] {
    flex: 0 0 110px;
  }
  .row input[type='range'] {
    flex: 1;
  }
</style>
