<script lang="ts">
  import { t, selectGroup } from '../stores/app'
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
</script>

<div class="group-tree">
  {#each flat as item (item.n.id)}
    <div
      class="tree-node"
      class:selected={selectedId === item.n.id}
      style="padding-left:{6 + item.depth * 4}px"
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
