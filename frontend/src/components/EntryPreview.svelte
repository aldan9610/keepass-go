<script lang="ts">

  import { onMount, onDestroy } from 'svelte'
  import { get } from 'svelte/store'
  import { t, selectEntry, settings, copyText } from '../stores/app'
  import KeePassIcon from '../lib/icons/KeePassIcon.svelte'
  import * as api from '../../wailsjs/go/main/App'
  import type { EntryDetail } from '../lib/types'
  import { estimateEntropyLocal } from '../lib/entropy'

  let { sessionId, entryId } = $props()
  const T = $derived($t)
  const hide = $derived($settings.hidePasswords)
  let revealed = $state(false)
  let detail = $state<EntryDetail | null>(null)
  let totp = $state<{ code: string; seconds: number } | null>(null)
  let totpTimer: ReturnType<typeof setInterval> | undefined
  let totpTimer2: ReturnType<typeof setInterval> | undefined

  $effect(() => {
    // reload when the selected entry changes
    entryId
    revealed = false
    load()
  })

  async function load() {
    detail = null
    totp = null
    if (!entryId) return
    detail = (await api.GetEntryDetail(sessionId, entryId)) as EntryDetail | null
    if (detail?.hasTotp) {
      await tickTotp()
      totpTimer = setInterval(tickTotp, 1000)
    }
  }

  async function tickTotp() {
    if (!entryId) return
    const res = await api.GetTOTP(sessionId, entryId)
    if (res && !res.error && res.code) {
      totp = { code: res.code, seconds: res.seconds }
    }
  }

  onMount(() => {
    totpTimer2 = setInterval(() => {
      if (detail?.hasTotp) tickTotp()
    }, 1000)
  })

  onDestroy(() => {
    if (totpTimer) clearInterval(totpTimer)
    if (totpTimer2) clearInterval(totpTimer2)
  })

  function fmt(s?: string, withTime = false): string {
    if (!s) return ''
    try {
      const d = new Date(s)
      return withTime ? d.toLocaleString() : d.toLocaleDateString()
    } catch {
      return s
    }
  }

  const strength = $derived(
    detail ? estimateEntropyLocal(detail.password) : 0,
  )
  const strengthClass = $derived(
    strength < 40 ? 'strength-bad' : strength < 65 ? 'strength-poor' : strength < 100 ? 'strength-weak' : strength < 128 ? 'strength-good' : 'strength-excellent',
  )
</script>

<div class="preview-panel">
  {#if !detail}
    <div class="dim">{T('previewNoSelection')}</div>
  {:else}
    <div class="preview-title-row">
      <KeePassIcon id={detail.iconId} size={22} />
      <span class="preview-title">{detail.title || '(no title)'}</span>
      {#if detail.expired}
        <span class="badge expired-badge">{T('expiredEntryTitle')}</span>
      {/if}
    </div>
    <div class="preview-grid">
      <span class="label">{T('previewUsername')}</span>
      <span class="value">{detail.username || '—'}</span>

      <span class="label">{T('previewPassword')}</span>
      <span class="value mono">
        {hide && !revealed ? '••••••••' : detail.password || '—'}
        {#if detail.password}
          <button class="link" onclick={() => (revealed = !revealed)}>{revealed ? '🚫' : '👁'}</button>
          <button class="link" onclick={() => copyText(detail!.password)}>⧉</button>
        {/if}
      </span>

      {#if detail.url}
        <span class="label">{T('previewURL')}</span>
        <span class="value">{detail.url}</span>
      {/if}

      {#if totp}
        <span class="label">{T('previewTOTP')}</span>
        <span class="value mono totp">
          {totp.code}
          <span class="totp-count">{totp.seconds}s</span>
          <button class="link" onclick={() => copyText(totp!.code)}>⧉</button>
        </span>
      {/if}

      {#if detail.notes}
        <span class="label">{T('previewNotes')}</span>
        <span class="value pre">{detail.notes}</span>
      {/if}

      {#if detail.tags.length > 0}
        <span class="label">{T('previewTags')}</span>
        <span class="value">{detail.tags.join(', ')}</span>
      {/if}

      {#if detail.attachments.length > 0}
        <span class="label">{T('previewAttachments')}</span>
        <span class="value">{detail.attachments.map((a) => a.name).join(', ')}</span>
      {/if}

      {#if detail.expires}
        <span class="label">{T('previewExpires')}</span>
        <span class="value" class:expired-text={detail.expired}>{fmt(detail.expiryTime, true)}</span>
      {/if}

      <span class="label">{T('colModified')}</span>
      <span class="value">{fmt(detail.modified, true)}</span>
    </div>

    {#if detail.password}
      <div class="strength-row">
        <div class="strength-bar"><div class={strengthClass} style="width:{Math.min(100, (strength / 128) * 100)}%"></div></div>
      </div>
    {/if}
  {/if}
</div>

<style>
  .link {
    border: none;
    background: transparent;
    cursor: default;
    padding: 0 3px;
    font-size: 12px;
  }
  .link:hover {
    opacity: 0.7;
  }
  .pre {
    white-space: pre-wrap;
    user-select: text;
  }
  .badge {
    font-size: 10.5px;
    padding: 2px 7px;
    border-radius: 8px;
    color: #fff;
  }
  .expired-badge {
    background: var(--danger);
  }
  .expired-text {
    color: var(--danger);
  }
  .totp-count {
    color: var(--fg-dim);
    margin-left: 6px;
    font-size: 11px;
  }
  .strength-row {
    margin-top: 8px;
    max-width: 280px;
  }
</style>
