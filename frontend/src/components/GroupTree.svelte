<script lang="ts">
	let { node, sessionId, selectedId, depth = 0 } = $props()

  import { get } from 'svelte/store'
  import { t, selectGroup } from '../stores/app'
  import KeePassIcon from '../lib/icons/KeePassIcon.svelte'
  import type { GroupNode } from '../lib/types'
  const T = $derived(get(t))
  let expanded = $state(node.expanded)

  function toggle() {
    expanded = !expanded
  }

  function select() {
    selectGroup(sessionId, node.id)
  }

  function onContext(e: MouseEvent) {
    e.preventDefault()
    select()
    window.dispatchEvent(
      new CustomEvent('keepass:groupContext', { detail: { x: e.clientX, y: e.clientY, groupId: node.id } }),
    )
  }
</script>

<div class="tree-node" class:selected={selectedId === node.id} style="padding-left:{6 + depth * 4}px" onclick={select} oncontextmenu={onContext}>
  {#if node.children && node.children.length > 0}
    <span class="expander" onclick={(e) => { e.stopPropagation(); toggle }}>{expanded ? '▾' : '▸'}</span>
  {:else}
    <span class="expander-placeholder"></span>
  {/if}
  <span class="icon"><KeePassIcon id={node.iconId} size={15} /></span>
  <span class="name">{node.isRecycleBin ? T('recycleBin') : node.name}</span>
  <span class="count">{node.allEntries}</span>
</div>

{#if expanded && node.children && node.children.length > 0}
  <div class="tree-children">
    {#each node.children as child (child.id)}
      <svelte:self node={child} {sessionId} {selectedId} depth={depth + 1} />
    {/each}
  </div>
{/if}

<style>
  .expander {
    width: 12px;
    font-size: 9px;
    color: var(--fg-dim);
    text-align: center;
    flex-shrink: 0;
  }
  .expander-placeholder {
    width: 12px;
    flex-shrink: 0;
  }
  .icon {
    display: inline-flex;
    flex-shrink: 0;
  }
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
  }
</style>
