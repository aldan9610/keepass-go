<script lang="ts">
  import { get } from 'svelte/store'
  import { modal, t } from '../stores/app'

  const T = $derived(get(t))

  function close() {
    modal.set({ kind: null, payload: {} })
  }
</script>

<div class="modal-backdrop" onmousedown={close}>
  <div class="modal" style="width:420px">
    <div class="modal-header">{T('menuAbout')}</div>
    <div class="modal-body about">
      <svg width="56" height="56" viewBox="0 0 24 24" fill="none" stroke="#3daee9" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
        <rect x="3" y="10" width="18" height="11" rx="2"/>
        <path d="M8 10V7a4 4 0 018 0v3"/>
        <circle cx="12" cy="15.5" r="1.4"/>
        <path d="M12 16.9v1.6"/>
      </svg>
      <h2 style="margin:8px 0 2px">keepass-go</h2>
      <p class="dim" style="margin:0">v0.1.0 — Go + Wails + Svelte 5</p>
      <p style="margin-top:14px">
        Clean-room password manager compatible with KDBX 3.1 / 4 (KeePass 2 / KeePassXC).
      </p>
      <p class="dim" style="font-size:11.5px">
        Not affiliated with the KeePassXC project. KDBX compatibility is provided by
        gokeepasslib (MIT).
      </p>
    </div>
    <div class="modal-footer">
      <button class="btn primary" onclick={close}>{T('close')}</button>
    </div>
  </div>
</div>

<style>
  .about {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
  }
</style>
