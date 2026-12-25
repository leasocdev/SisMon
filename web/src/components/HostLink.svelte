<script lang="ts">
  // The IP / DNS name of a device; a link to its web page (new tab) when web access is on.
  let { host, url = '' }: { host: string; url?: string } = $props();
</script>

{#if url}<a class="host" href={url} target="_blank" rel="noopener noreferrer" title={url}>{host}<span aria-hidden="true">&nbsp;↗</span><span class="sr-only"> (pagina echipamentului, în tab nou)</span></a>{:else}<span class="host">{host}</span>{/if}

<style>
  .host {
    font-family: var(--mono);
  }
  span.host {
    color: var(--muted);
  }
</style>
