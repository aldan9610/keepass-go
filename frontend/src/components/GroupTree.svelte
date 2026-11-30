<script lang="ts">
  import { t, selectGroup, toast } from '../stores/app'
  import { afterMutation } from '../lib/actions'
  import * as api from '../../wailsjs/go/main/App'
  import KeePassIcon from '../lib/icons/KeePassIcon.svelte'
  import type { GroupNode } from '../lib/types'

  let { node, sessionId, selectedId }: { node: GroupNode; sessionId: string; selectedId: string } =
    $props()

  const T = $derived($t)

  // local expansion state keyed by group id
  let expanded = $state<Record<string, boolean>>({ [node.id]: true })

  interface FlatNode {
    n: GroupNode
    depth: number
  }

  // flatten the tree according to expansion state (iterative, no recursion in markup)
  const flat = $derived.by(() => {
    const out: FlatNode[] = []
    const walk = (n: GroupNode, depth: number) => {
      out.push({ n, depth })
      if (expanded[n.id] && n.children) {
        for (const c of n.children) walk(c, depth + 1)
      }
    }
    walk(node, 0)
    return out
  })

  function toggle(id: string) {
    expanded[id] = !expanded[id]
    expanded = { ...expanded }
  }

  function select(n: GroupNode) {
    selectGroup(sessionId, n.id)
  }

  function onContext(e: MouseEvent, n: GroupNode) {
    e.preventDefault()
    select(n)
    window.dispatchEvent(
      new CustomEvent('keepass:groupContext', {
        detail: { x: e.clientX, y: e.clientY, groupId: n.id },
      }),
    )
  }

  // ---------- drag & drop (groups between groups, entries into groups) ----------
  function onDragStart(e: DragEvent, n: GroupNode) {
    if (n.isRecycleBin) {
      e.preventDefault()
      return
    }
    e.stopPropagation()
    e.dataTransfer?.setData('application/x-keepass-group', n.id)
    if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move'
  }

  function onDragOver(e: DragEvent) {
    e.preventDefault()
    if (e.dataTransfer) e.dataTransfer.dropEffect = 'move'
  }

  async function onDrop(e: DragEvent, target: GroupNode) {
    e.preventDefault()
    e.stopPropagation()
    const groupId = e.dataTransfer?.getData('application/x-keepass-group') ?? ''
    const entryId = e.dataTransfer?.getData('application/x-keepass-entry') ?? ''
    let moved = false
    let failed = ''
    if (groupId) {
      if (groupId === target.id) return
      const res = await api.MoveGroup(sessionId, groupId, target.id)
      if (res.ok) {
        selectGroup(sessionId, groupId)
        expanded[target.id] = true
        expanded = { ...expanded }
        moved = true
      } else failed = String(res.error)
    } else if (entryId) {
      const res = await api.MoveEntry(sessionId, entryId, target.id)
      if (res.ok) moved = true
      else failed = String(res.error)
    } else {
      return
    }
    if (failed) toast(failed, 'error')
    if (moved) await afterMutation(sessionId)
  }
</script>

<div class="group-tree">
  {#each flat as item (item.n.id)}
    <div
      class="tree-node"
      class:selected={selectedId === item.n.id}
      style="padding-left:{6 + item.depth * 4}px"
      draggable={item.n.isRecycleBin ? false : true}
      ondragstart={(e) => onDragStart(e, item.n)}
      ondragover={onDragOver}
      ondrop={(e) => onDrop(e, item.n)}
      onclick={() => select(item.n)}
      oncontextmenu={(e) => onContext(e, item.n)}
    >
      {#if item.n.children && item.n.children.length > 0}
        <span class="expander" onclick={(e) => { e.stopPropagation(); toggle(item.n.id) }}>
          {expanded[item.n.id] ? '▾' : '▸'}
        </span>
      {:else}
        <span class="expander-placeholder"></span>
      {/if}
      <span class="icon"><KeePassIcon id={item.n.iconId} size={15} /></span>
      <span class="name">{item.n.isRecycleBin ? T('recycleBin') : item.n.name}</span>
      <span class="count">{item.n.allEntries}</span>
    </div>
  {/each}
</div>
