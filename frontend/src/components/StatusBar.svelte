<script lang="ts">
  import { get } from 'svelte/store'
  import { t, tabs, activeTabId, statusMessage } from '../stores/app'
  import { changeLanguage, settings } from '../stores/app'

  const T = $derived(get(t))
  const tab = $derived(get(tabs).find((x) => x.info.id === get(activeTabId)) ?? null)
  const lang = $derived(get(settings).language)

  async function toggleLang() {
    await changeLanguage(lang === 'en' ? 'es' : 'en')
  }
</script>

<div class="statusbar">
  {#if tab}
    <span>{tab.info.path}</span>
    <span>{tab.info.version}</span>
    {#if tab.info.dirty}<span class="dirty">●</span>{/if}
  {:else}
    <span>{get(statusMessage)}</span>
  {/if}
  <span style="margin-left:auto"></span>
  <button class="lang-btn" onclick={toggleLang} title="Language / Idioma">
    {lang === 'en' ? 'ES' : 'EN'}
  </button>
</div>

<style>
  .lang-btn {
    height: 16px;
    padding: 0 7px;
    font-size: 10.5px;
    border: 1px solid var(--border);
    border-radius: 3px;
    background: var(--bg-base);
    cursor: default;
  }
  .lang-btn:hover {
    border-color: var(--accent);
  }
  .dirty {
    color: var(--warning);
  }
</style>
