<script lang="ts">

  import { get } from 'svelte/store'
  import { t, toast, copyText } from '../stores/app'
  import { strengthClass } from '../lib/entropy'
  import type { GeneratorConfig, GeneratorResult } from '../lib/types'
  import * as api from '../../wailsjs/go/main/App'

  // embedded = opened from the entry editor (no backdrop close-on-outside)
  let { embedded = false, onUse, onClose } = $props()
  const T = $derived($t)

  let cfg = $state<GeneratorConfig>({
    length: 32,
    upper: true,
    lower: true,
    numbers: true,
    braces: true,
    punctuation: true,
    quotes: true,
    dashes: true,
    math: true,
    logograms: true,
    extendedAscii: false,
    excludeChars: '',
    extraChars: '',
    excludeLookAlike: false,
    everyGroup: true,
    hex: false,
    mode: 'password',
    wordCount: 7,
    separator: ' ',
    wordCase: 'lower',
  })

  let result = $state<GeneratorResult | null>(null)

  $effect(() => {
    regenerate()
  })

  async function regenerate() {
    result = (await api.GeneratePassword(cfg)) as GeneratorResult
  }

  async function copy() {
    if (result?.value) await copyText(result.value)
  }

  function use() {
    if (result?.value) onUse?.(result.value)
  }

  function close() {
    onClose?.()
  }
</script>

<div
  class="modal-backdrop"
  class:solid={embedded}
  onmousedown={() => {
    if (!embedded) close()
  }}
>
<div class="modal" style="width:560px">
  <div class="modal-header">{T('generatorTitle')}</div>

  <div class="dlg-tabs">
    <div class="dlg-tab" class:active={cfg.mode === 'password'} onclick={() => { cfg.mode = 'password'; regenerate() }}>
      {T('genModePass')}
    </div>
    <div class="dlg-tab" class:active={cfg.mode === 'passphrase'} onclick={() => { cfg.mode = 'passphrase'; regenerate() }}>
      {T('genModePhrase')}
    </div>
  </div>

  <div class="modal-body">
    <div class="result-row">
      <input class="mono result" type="text" readonly value={result?.value ?? ''} />
      <button class="btn" onclick={regenerate} title="⟳">⟳</button>
      <button class="btn" onclick={copy}>{T('genCopy')}</button>
    </div>
    {#if result}
      <div class="strength-row">
        <div class="strength-bar">
          <div class={strengthClass(result.entropy)} style="width:{Math.min(100, (result.entropy / 128) * 100)}%"></div>
        </div>
        <span class="dim">{result.entropy} bits — {T('strength' + result.strength.charAt(0).toUpperCase() + result.strength.slice(1))}</span>
      </div>
    {/if}

    {#if cfg.mode === 'password'}
      <div class="form-grid" style="margin-top:14px">
        <span class="form-label">{T('genLength')}</span>
        <div class="check-row">
          <input type="range" min="4" max="128" bind:value={cfg.length} oninput={regenerate} />
          <span style="width:36px">{cfg.length}</span>
        </div>

        <span class="form-label">{T('genHex')}</span>
        <div class="check-row">
          <input type="checkbox" id="hex" bind:checked={cfg.hex} onchange={regenerate} />
        </div>

        <span class="form-label">{T('genUpper')}</span>
        <div class="check-row"><input type="checkbox" bind:checked={cfg.upper} onchange={regenerate} id="u" /><label for="u">A-Z</label></div>
        <span class="form-label">{T('genLower')}</span>
        <div class="check-row"><input type="checkbox" bind:checked={cfg.lower} onchange={regenerate} id="l" /><label for="l">a-z</label></div>
        <span class="form-label">{T('genNumbers')}</span>
        <div class="check-row"><input type="checkbox" bind:checked={cfg.numbers} onchange={regenerate} id="n" /><label for="n">0-9</label></div>
        <span class="form-label">{T('genBraces')}</span>
        <div class="check-row"><input type="checkbox" bind:checked={cfg.braces} onchange={regenerate} id="br" /><label for="br">{'{}[]()'}</label></div>
        <span class="form-label">{T('genPunctuation')}</span>
        <div class="check-row"><input type="checkbox" bind:checked={cfg.punctuation} onchange={regenerate} id="pu" /><label for="pu">,:;.</label></div>
        <span class="form-label">{T('genQuotes')}</span>
        <div class="check-row"><input type="checkbox" bind:checked={cfg.quotes} onchange={regenerate} id="q" /><label for="q">"'</label></div>
        <span class="form-label">{T('genDashes')}</span>
        <div class="check-row"><input type="checkbox" bind:checked={cfg.dashes} onchange={regenerate} id="d" /><label for="d">-_\</label></div>
        <span class="form-label">{T('genMath')}</span>
        <div class="check-row"><input type="checkbox" bind:checked={cfg.math} onchange={regenerate} id="m" /><label for="m">+=&lt;&gt;*^%</label></div>
        <span class="form-label">{T('genLogograms')}</span>
        <div class="check-row"><input type="checkbox" bind:checked={cfg.logograms} onchange={regenerate} id="lo" /><label for="lo">#$&amp;@!?</label></div>

        <span class="form-label">{T('genExcludeChars')}</span>
        <input type="text" bind:value={cfg.excludeChars} oninput={regenerate} class="mono" />
        <span class="form-label">{T('genExtraChars')}</span>
        <input type="text" bind:value={cfg.extraChars} oninput={regenerate} class="mono" />
        <span class="form-label">{T('genLookAlike')}</span>
        <div class="check-row">
          <input type="checkbox" id="la" bind:checked={cfg.excludeLookAlike} onchange={regenerate} />
          <label for="la">Il1O0</label>
        </div>
        <span class="form-label">{T('genEveryGroup')}</span>
        <div class="check-row">
          <input type="checkbox" id="eg" bind:checked={cfg.everyGroup} onchange={regenerate} />
        </div>
      </div>
    {:else}
      <div class="form-grid" style="margin-top:14px">
        <span class="form-label">{T('genWordCount')}</span>
        <div class="check-row">
          <input type="range" min="3" max="20" bind:value={cfg.wordCount} oninput={regenerate} />
          <span style="width:36px">{cfg.wordCount}</span>
        </div>
        <span class="form-label">{T('genSeparator')}</span>
        <input type="text" bind:value={cfg.separator} oninput={regenerate} style="width:60px" />
        <span class="form-label">{T('genWordCase')}</span>
        <select bind:value={cfg.wordCase} onchange={regenerate}>
          <option value="lower">{T('genCaseLower')}</option>
          <option value="upper">{T('genCaseUpper')}</option>
          <option value="title">{T('genCaseTitle')}</option>
        </select>
      </div>
    {/if}
  </div>

  <div class="modal-footer">
    {#if embedded}
      <button class="btn" onclick={close}>{T('cancel')}</button>
    {/if}
    <button class="btn" onclick={close}>{T('close')}</button>
    <button class="btn primary" onclick={use}>{T('genUse')}</button>
  </div>
</div>

</div>

<style>
  .result-row {
    display: flex;
    gap: 6px;
  }
  .result-row .result {
    flex: 1;
    height: 34px;
    font-size: 14px;
    user-select: text;
  }
  .strength-row {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 8px;
  }
  .strength-row .strength-bar {
    flex: 1;
    max-width: 260px;
  }
</style>
