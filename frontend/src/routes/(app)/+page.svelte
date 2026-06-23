<script lang="ts">
	import Feed from '$lib/components/feed.svelte';
	import { Button } from '$lib/components/ui/button';
	import { ButtonGroup } from '$lib/components/ui/button-group';
	import { getEventStore } from '$lib/stores/events.svelte.js';
	import type { LogFilter } from '$lib/stores/events.svelte.js';
	import { getLogStore } from '$lib/stores/logs.svelte.js';

	const events = getEventStore();
	const logStore = getLogStore();

	let activeFilter = $state<LogFilter>('all');
</script>

{#snippet filterButton(key: LogFilter, label: string, count: number)}
	<Button
		variant={activeFilter === key ? 'default' : 'outline'}
		onclick={() => (activeFilter = activeFilter === key ? 'all' : key)}
	>
		{label}
		<span class="tabular-nums ml-1">{count}</span>
	</Button>
{/snippet}

<section class="p-4 flex-1 min-h-0 flex flex-col">
	<h1 class="text-2xl font-bold mb-4">Feed</h1>

	<div class="mb-2 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-2">
		<div class="w-full overflow-x-auto pb-1 sm:pb-0 sm:w-auto">
			<ButtonGroup>
				{@render filterButton('all', 'All actions', events.counts.total)}
				{@render filterButton('info', 'Info', events.counts.info)}
				{@render filterButton('ok', 'Ok', events.counts.ok)}
				{@render filterButton('warn', 'Warnings', events.counts.warnings)}
				{@render filterButton('error', 'Errors', events.counts.errors)}
			</ButtonGroup>
		</div>
		<Button variant="outline" class="w-full sm:w-auto shrink-0" onclick={() => logStore.flush()}
			>Flush logs</Button
		>
	</div>

	<section class="border w-full flex-1 min-h-0">
		<Feed filter={activeFilter} />
	</section>
</section>
