<script lang="ts">
	import * as Sidebar from '$lib/components/ui/sidebar/index';
	import { Button } from './ui/button';
	import { getEventStore } from '$lib/stores/events.svelte.js';
	import { formatNextScan } from '$lib/utils';
	import AiModule from './sidebar/ai-module.svelte';
	import ScrapingModule from './sidebar/scraping-module.svelte';

	import { getSettingsStore } from '$lib/stores/settings.svelte.js';

	const events = getEventStore();
	const settings = getSettingsStore();
</script>

<Sidebar.Footer>
	<AiModule />
	<ScrapingModule />

	<div class="flex flex-col items-center gap-0.5 h-7">
		{#if events.nextScan}
			<Button
				variant="ghost"
				type="button"
				onclick={() => settings.toggle24h()}
				class="text-xs text-foreground/60 w-full px-2"
			>
				<span class="group-data-[collapsible=icon]:hidden truncate">
					Next scan: {formatNextScan(events.nextScan, settings.use24h)}
				</span>
			</Button>
		{/if}
	</div>
</Sidebar.Footer>
