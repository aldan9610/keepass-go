<script lang="ts">
  import { toasts } from '../stores/app'
</script>

<div class="toasts">
  {#each $toasts as toast (toast.id)}
    <div class="toast" class:error={toast.kind === 'error'}>{toast.text}</div>
  {/each}
</div>
