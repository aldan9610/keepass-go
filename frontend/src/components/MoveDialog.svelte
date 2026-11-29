<script lang="ts">
  import { get } from 'svelte/store'
  import { modal, t, toast } from '../stores/app'
  import { currentTab, afterMutation } from '../lib/actions'
  import * as api from '../../wailsjs/go/main/App'

  const T = $derived(get(t))
  const m = $derived(get(modal))
  const tab = $derived(currentTab())

  let entryId = $state('')
  let selected = $state('')
  let busy = $state(false)

  $effect(() => {
    entryId = m.payload?.entryId ?? ''
    selected = ''
  })

  function flatten(node: any, depth = 0, out: { id: string; name: string; depth: number }[] = []) {
    if (!node) return out
    out.push({ id: node.id, name: node.isRecycleBin ? T('recycleBin') : node.name, depth })
    for (const c of node.children ?? []) flatten(c, depth + 1, out)
    return out
  }

  const groups = $derived(tab?.tree ? flatten(tab.tree) : [])

  async function move() {
    if (!tab || !entryId || !selected) return
    busy = true
    try {
      const res = await api.MoveEntry(tab.info.id, entryId, selected)
      if (res.ok) {
        await afterMutation(tab.info.id)
        modal.set({ kind: null, payload: {} })
      } else toast(String(res.error), 'error')
    } finally {
      busy = false
    }
  }

  function cancel() {
    modal.set({ kind: null, payload: {} })
  }
</script>

<div class="modal-backdrop" onmousedown={cancel}>
  <div class="modal" style="width:380px">
    <div class="modal-header">{T('menuMoveToGroup')}</div>
    <div class="modal-body">
      <div class="group-list">
        {#each groups as g (g.id)}
          <div class="tree-node" class:selected={selected === g.id} style="padding-left:{8 + g.depth * 16}px" onclick={() => (selected = g.id)}>
            {g.name}
          </div>
        {/each}
      </div>
    </div>
    <div class="modal-footer">
      <button class="btn" onclick={cancel}>{T('cancel')}</button>
      <button class="btn primary" disabled={busy || !selected} onclick={move}>{T('ok')}</button>
    </div>
  </div>
</div>

<style>
  .group-list {
    max-height: 320px;
    overflow: auto;
  }
</style>
