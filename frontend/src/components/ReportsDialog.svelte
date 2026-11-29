<script lang="ts">
  import { untrack } from 'svelte'
  import { modal, t, toast, settings } from '../stores/app'
  import { currentTab } from '../lib/actions'
  import * as api from '../../wailsjs/go/main/App'

  const T = $derived($t)
  const tab = $derived(currentTab())
  const m = $derived($modal)

  // initial tab comes from the menu entry: health | hibp | stats
  let activeTab = $state<'health' | 'hibp' | 'stats'>('health')
  let busy = $state(false)

  // health check
  let health = $state<any>(null)
  // hibp
  let hibp = $state<any>(null)
  let listPath = $state('')
  let hashesLoaded = $state(0)
  // stats
  let stats = $state<any>(null)

  // Reset + initial load. untrack(): the async loaders write state (busy,
  // health, ...) that must not re-trigger this effect, and reading m.kind is
  // the only dependency we want.
  $effect(() => {
    const kind = m.kind // 'reportsHealth' | 'reportsHibp' | 'reportsStats'
    if (kind !== 'reportsHealth' && kind !== 'reportsHibp' && kind !== 'reportsStats') return
    untrack(() => {
      activeTab = kind === 'reportsHibp' ? 'hibp' : kind === 'reportsStats' ? 'stats' : 'health'
      health = null
      hibp = null
      stats = null
      listPath = ''
      hashesLoaded = 0
      if (activeTab === 'health') runHealth()
      if (activeTab === 'stats') runStats()
    })
  })

  async function runHealth() {
    if (!tab || busy) return
    busy = true
    try {
      const res = (await api.GetHealthCheck(tab.info.id)) as any
      if (res?.ok) health = res.report
      else toast(String(res?.error ?? 'error'), 'error')
    } finally {
      busy = false
    }
  }

  async function browseList() {
    if (!tab) return
    const p = await api.OpenFileDialog2(T('repHibpSelectList'), '')
    if (p) {
      listPath = p
      await runHibp()
    }
  }

  async function runHibp() {
    if (!tab || busy) return
    if (!listPath) {
      await browseList()
      return
    }
    busy = true
    try {
      const res = (await api.CheckHIBP(tab.info.id, listPath)) as any
      if (res?.ok) {
        hibp = res.report
        hashesLoaded = res.hashes
      } else {
        toast(String(res?.error ?? 'error'), 'error')
      }
    } finally {
      busy = false
    }
  }

  async function runStats() {
    if (!tab || busy) return
    busy = true
    try {
      const res = (await api.GetStatistics(tab.info.id)) as any
      if (res?.ok) stats = res.report
      else toast(String(res?.error ?? 'error'), 'error')
    } finally {
      busy = false
    }
  }

  const reasonLabel: Record<string, string> = $derived({
    weak: T('repWeak'),
    short: T('repShort'),
    reused: T('repReused'),
    old: T('repOld'),
    similar: T('repSimilar'),
    empty: T('repEmpty'),
  })

  const hidePasswords = $derived($settings.hidePasswords)

  function cancel() {
    modal.set({ kind: null, payload: {} })
  }
</script>

<div class="modal-backdrop" onmousedown={cancel}>
  <div class="modal" style="width:680px" onmousedown={(e) => e.stopPropagation()}>
    <div class="modal-header">{T('menuReports')}</div>
    <div class="dlg-tabs">
      <div class="dlg-tab" class:active={activeTab === 'health'} onclick={() => { activeTab = 'health'; if (!health) runHealth() }}>
        {T('repHealthCheck')}
      </div>
      <div class="dlg-tab" class:active={activeTab === 'hibp'} onclick={() => (activeTab = 'hibp')}>
        {T('repHibp')}
      </div>
      <div class="dlg-tab" class:active={activeTab === 'stats'} onclick={() => { activeTab = 'stats'; if (!stats) runStats() }}>
        {T('repStats')}
      </div>
    </div>

    <div class="modal-body">
      {#if activeTab === 'health'}
        <p class="dim" style="margin-top:0">{T('repHealthCheckHint')}</p>
        {#if busy}
          <p class="dim">{T('repLoading')}</p>
        {:else if health && health.items.length > 0}
          <table class="entry-table" style="width:100%">
            <thead>
              <tr>
                <th>{T('colTitle')}</th>
                <th>{T('colUsername')}</th>
                <th>{T('colPassword')}</th>
                <th>{T('colEntropy')}</th>
                <th>{T('colReasons')}</th>
              </tr>
            </thead>
            <tbody>
              {#each health.items as it (it.entryId)}
                <tr>
                  <td>{it.title}</td>
                  <td>{it.username}</td>
                  <td class="mono">{hidePasswords ? '••••••' : it.password}</td>
                  <td>{it.entropy} bits</td>
                  <td>
                    {#each it.reasons as r}
                      <span class="reason-chip" class:danger={r === 'weak' || r === 'reused' || r === 'empty'}>{reasonLabel[r] ?? r}</span>
                    {/each}
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        {:else if health}
          <p class="dim">{T('repNoProblems')}</p>
        {/if}
      {:else if activeTab === 'hibp'}
        <p class="dim" style="margin-top:0">{T('repHibpHint')}</p>
        <div style="display:flex; gap:8px; align-items:center; margin-bottom:10px">
          <button class="btn" onclick={browseList}>{listPath ? T('repRecheck') : T('repHibpBrowse')}</button>
          {#if hashesLoaded > 0}
            <span class="dim">{hashesLoaded.toLocaleString()} {T('repHibpListLoaded')}</span>
          {/if}
        </div>
        {#if busy}
          <p class="dim">{T('repLoading')}</p>
        {:else if hibp}
          <p class="dim" style="margin:4px 0 8px">
            {T('repChecked')}: {hibp.checked} · {T('repSkipped')}: {hibp.skipped} ·
            {hibp.compromised.length} {T('repCompromised')}
          </p>
          {#if hibp.compromised.length > 0}
            <table class="entry-table" style="width:100%">
              <thead>
                <tr>
                  <th>{T('colTitle')}</th>
                  <th>{T('colUsername')}</th>
                  <th>{T('colPassword')}</th>
                  <th>{T('colOccurrences')}</th>
                </tr>
              </thead>
              <tbody>
                {#each hibp.compromised as it (it.entryId)}
                  <tr>
                    <td>{it.title}</td>
                    <td>{it.username}</td>
                    <td class="mono">{hidePasswords ? '••••••' : it.password}</td>
                    <td>{it.occurrences.toLocaleString()}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          {:else}
            <p class="dim">{T('repHibpNone')}</p>
          {/if}
        {/if}
      {:else}
        {#if busy}
          <p class="dim">{T('repLoading')}</p>
        {:else if stats}
          <div class="stats-grid">
            {#each [
              [T('statTotalEntries'), stats.totalEntries],
              [T('statUniquePasswords'), stats.uniquePasswords],
              [T('statWithTotp'), stats.withTotp],
              [T('statWithAttachments'), stats.withAttachments],
              [T('statWithURL'), stats.withURL],
              [T('statExpired'), stats.expired],
              [T('statExpiringSoon'), stats.expiringSoon],
              [T('statGroups'), stats.groups],
              [T('statRecycleBin'), stats.recycleBin],
              [T('statAvgEntropy'), Math.round(stats.avgEntropy) + ' bits'],
              [T('statMinEntropy'), stats.minEntropy + ' bits'],
              [T('statMaxEntropy'), stats.maxEntropy + ' bits'],
              [T('statAvgAge'), Math.round(stats.avgAgeDays) + ' ' + T('statDays')],
            ] as [label, value] (label)}
              <div class="stat-cell">
                <div class="stat-value">{value}</div>
                <div class="stat-label">{label}</div>
              </div>
            {/each}
          </div>
        {/if}
      {/if}
    </div>
    <div class="modal-footer">
      {#if activeTab === 'health'}
        <button class="btn" disabled={busy} onclick={runHealth}>{busy ? '…' : T('repRecheck')}</button>
      {:else if activeTab === 'hibp' && listPath}
        <button class="btn" disabled={busy} onclick={runHibp}>{busy ? '…' : T('repRecheck')}</button>
      {/if}
      <button class="btn" onclick={cancel}>{T('close')}</button>
    </div>
  </div>
</div>

<style>
  .reason-chip {
    display: inline-block;
    padding: 1px 7px;
    margin: 1px 3px 1px 0;
    border-radius: 8px;
    border: 1px solid var(--border);
    font-size: 11px;
    background: var(--bg-alt);
  }
  .reason-chip.danger {
    border-color: var(--danger);
    color: var(--danger);
  }
  .stats-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
    gap: 8px;
  }
  .stat-cell {
    padding: 10px 12px;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-alt);
    text-align: center;
  }
  .stat-value {
    font-size: 18px;
    font-weight: 600;
    color: var(--fg-text);
  }
  .stat-label {
    margin-top: 3px;
    font-size: 11px;
    color: var(--fg-dim);
  }
</style>
