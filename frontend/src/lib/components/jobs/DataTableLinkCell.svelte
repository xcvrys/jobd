<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import ExternalLink from '@lucide/svelte/icons/external-link';

	let { url }: { url: string } = $props();

	const display = $derived.by(() => {
		try {
			return new URL(url).hostname.replace(/^www\./, '');
		} catch {
			return url;
		}
	});
</script>

<Button variant="link" href={url} class="p-0" target="_blank" rel="noreferrer">
	{display}
	<ExternalLink size={12} />
</Button>
