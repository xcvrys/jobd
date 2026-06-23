<script lang="ts">
	import { Badge } from '$lib/components/ui/badge';
	import type { BadgeVariant } from '$lib/components/ui/badge/badge.svelte';
	import * as Table from '$lib/components/ui/table';
	import type { Scrape } from '$lib/types';

	type Props = {
		scrape: Scrape;
		scraperName: string;
		isSelected?: boolean;
		onclick?: () => void;
	};

	let { scrape, scraperName, isSelected = false, onclick }: Props = $props();

	function statusVariant(status: Scrape['status']): BadgeVariant {
		switch (status) {
			case 'done':
				return 'default';
			case 'running':
				return 'secondary';
			case 'error':
				return 'destructive';
			case 'cancelled':
				return 'outline';
			default:
				return 'outline';
		}
	}
</script>

<Table.Row
	class="cursor-pointer transition-colors hover:bg-muted/50 {isSelected ? 'bg-muted/50' : ''}"
	{onclick}
	tabindex={0}
	onkeydown={(e) => {
		if (e.key === 'Enter' || e.key === ' ') {
			e.preventDefault();
			onclick?.();
		}
	}}
>
	<Table.Cell class="pl-20 font-medium text-xs">
		{scraperName}
	</Table.Cell>
	<Table.Cell>
		<Badge variant={statusVariant(scrape.status)}>{scrape.status}</Badge>
	</Table.Cell>
	<Table.Cell class="text-xs">{scrape.jobs_found}</Table.Cell>
	<Table.Cell class="text-xs">{scrape.jobs_new}</Table.Cell>
	<Table.Cell class="text-destructive text-xs">
		{#if scrape.status === 'error' && scrape.error}{scrape.error}{/if}
	</Table.Cell>
</Table.Row>
