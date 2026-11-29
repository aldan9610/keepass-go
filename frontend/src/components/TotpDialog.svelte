<script lang="ts">

  import { onDestroy } from 'svelte'
  import { get } from 'svelte/store'
  import { modal, t, toast, copyText } from '../stores/app'
  import { currentTab, afterMutation } from '../lib/actions'
  import * as api from '../../wailsjs/go/main/App'

  let { mode } = $props()
  const T = $derived($t)
  const m = $derived($modal)
  const tab = $derived(currentTab())

  let entryId = $state('')
  let code = $state('')
  let seconds = $state(0)
  let timer: ReturnType<typeof setInterval> | undefined

  // setup form
  let secret = $state('')
  let issuer = $state('')
  let digits = $state(6)
  let period = $state(30)
  let algorithm = $state('SHA1')
  let steam = $state(false)
  let busy = $state(false)

  $effect(() => {
    entryId = m.payload?.entryId ?? ''
    if (mode === 'totpShow' && entryId) tick()
  })

  async function tick() {
    if (!tab || !entryId) return
    const res = await api.GetTOTP(tab.info.id, entryId)
    if (res && !res.error && res.code) {
      code = res.code
      seconds = res.seconds
    } else {
      code = ''
      // entry has no TOTP yet: switch to setup mode
      modal.set({ kind: 'totpSetup', payload: { entryId } })
    }
  }

  onDestroy(() => {
    if (timer) clearInterval(timer)
  })

  $effect(() => {
    if (mode === 'totpShow') {
      timer = setInterval(tick, 1000)
      return () => {
        if (timer) clearInterval(timer)
      }
    }
  })

  async function save() {
    if (!tab || !entryId) return
    busy = true
    try {
      const res = await api.SetTOTP(tab.info.id, entryId, {
        secret: secret.replace(/\s+/g, ''),
        issuer,
        algorithm,
        digits: steam ? 5 : digits,
        period,
        encoder: steam ? 'steam' : '',
      })
      if (res.ok) {
        await afterMutation(tab.info.id)
        modal.set({ kind: null, payload: {} })
      } else toast(String(res.error), 'error')
    } finally {
      busy = false
    }
  }

  async function remove() {
    if (!tab || !entryId) return
    const res = await api.RemoveTOTP(tab.info.id, entryId)
    if (res.ok) {
      await afterMutation(tab.info.id)
      modal.set({ kind: null, payload: {} })
    } else toast(String(res.error), 'error')
  }

  function cancel() {
    modal.set({ kind: null, payload: {} })
  }
</script>

<div class="modal-backdrop" onmousedown={cancel}>
  <div class="modal" style="width:420px">
    <div class="modal-header">
      {mode === 'totpShow' ? T('totpTitle') : T('totpSetup')}
    </div>
    <div class="modal-body">
      {#if mode === 'totpShow'}
        <div class="totp-display">
          <span class="totp-code mono">{code.slice(0, 3)} {code.slice(3)}</span>
          <span class="totp-countdown" class:urgent={seconds <= 5}>{seconds}s</span>
        </div>
      {:else}
        <div class="form-grid">
          <span class="form-label">{T('totpSecret')}</span>
          <input type="text" class="mono" bind:value={secret} placeholder="JBSWY3DPEHPK3PXP" />
          <span class="form-label">Issuer</span>
          <input type="text" bind:value={issuer} />
          <span class="form-label">{T('totpDigits')}</span>
          <select bind:value={digits} disabled={steam}>
            <option value={6}>6</option>
            <option value={7}>7</option>
            <option value={8}>8</option>
          </select>
          <span class="form-label">{T('totpPeriod')}</span>
          <input type="number" bind:value={period} min="1" max="120" />
          <span class="form-label">{T('totpAlgorithm')}</span>
          <select bind:value={algorithm} disabled={steam}>
            <option value="SHA1">SHA-1</option>
            <option value="SHA256">SHA-256</option>
            <option value="SHA512">SHA-512</option>
          </select>
          <span class="form-label">{T('totpSteam')}</span>
          <div class="check-row">
            <input type="checkbox" id="steam" bind:checked={steam} />
            <label for="steam">Steam</label>
          </div>
        </div>
      {/if}
    </div>
    <div class="modal-footer">
      {#if mode === 'totpShow'}
        <button class="btn" onclick={remove}>{T('menuSetupTOTP')} ⟲</button>
        <button class="btn primary" onclick={() => code && copyText(code)}>{T('genCopy')}</button>
      {:else}
        <button class="btn" onclick={cancel}>{T('cancel')}</button>
        <button class="btn primary" disabled={busy || !secret.trim()} onclick={save}>{T('save')}</button>
      {/if}
    </div>
  </div>
</div>

<style>
  .totp-display {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 16px;
    padding: 18px 0;
  }
  .totp-code {
    font-size: 30px;
    letter-spacing: 3px;
    user-select: text;
  }
  .totp-countdown {
    font-size: 15px;
    color: var(--fg-dim);
  }
  .totp-countdown.urgent {
    color: var(--danger);
    font-weight: 700;
  }
</style>
