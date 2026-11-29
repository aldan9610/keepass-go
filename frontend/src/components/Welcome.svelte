<script lang="ts">
  import { get } from 'svelte/store'
  import { t, modal } from '../stores/app'
  import { openDatabaseDialog } from '../lib/actions'

  const T = $derived(get(t))
</script>

<div class="welcome">
  <svg width="72" height="72" viewBox="0 0 24 24" fill="none" stroke="#3daee9" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
    <rect x="3" y="10" width="18" height="11" rx="2"/>
    <path d="M8 10V7a4 4 0 018 0v3"/>
    <circle cx="12" cy="15.5" r="1.4"/>
    <path d="M12 16.9v1.6"/>
  </svg>
  <h1>{T('welcomeTitle')}</h1>
  <p>{T('welcomeText')}</p>
  <div class="welcome-actions">
    <button class="btn primary" onclick={() => modal.set({ kind: 'newDatabase', payload: {} })}>
      {T('createDatabase')}
    </button>
    <button class="btn" onclick={openDatabaseDialog}>{T('openDatabase')}</button>
  </div>
</div>
