<script lang="ts">
	import { fly, slide } from 'svelte/transition';
	import { cubicOut } from 'svelte/easing';
	import type { TransitionConfig } from 'svelte/transition';
	import { Button } from '$lib/components/ui/button';
	import XIcon from '@lucide/svelte/icons/x';
	import type { Job } from '$lib/types';
	import DataTable from '../jobs/data-table.svelte';
	import type { ColumnDef } from '@tanstack/table-core';

	function panelTransition(node: Element): TransitionConfig {
		if (window.innerWidth < 1024) {
			return fly(node, { x: 400, duration: 220, easing: cubicOut });
		}
		return slide(node, { axis: 'x', duration: 200 });
	}

	let {
		scraperName,
		jobs,
		onclose
	}: {
		scraperName: string;
		jobs: Job[];
		onclose: () => void;
	} = $props();

	const jobColumns: ColumnDef<Job>[] = [
		{ id: 'title', accessorKey: 'title', header: 'Title' },
		{ id: 'company', accessorKey: 'company', header: 'Company' },
		{ id: 'ai_score', accessorKey: 'ai_score', header: 'AI Score' },
		{ id: 'status', accessorKey: 'status', header: 'Status' }
	];
</script>

<div
	transition:panelTransition
	class="absolute inset-0 z-10 lg:relative lg:inset-auto lg:z-auto lg:w-[600px] lg:max-w-[50vw] lg:shrink-0 border-l flex flex-col overflow-hidden bg-background"
>
	<div class="flex items-center justify-between px-4 h-12 border-b border-border shrink-0">
		<span class="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
			{scraperName} Scrape Jobs
		</span>
		<Button variant="ghost" size="icon" class="h-6 w-6" onclick={onclose}>
			<XIcon size={14} />
		</Button>
	</div>

	<div class="flex-1 overflow-auto bg-muted/5">
		{#if jobs.length === 0}
			<div class="p-8 flex items-center justify-center text-sm text-muted-foreground h-full">
				No jobs found in this scrape.
			</div>
		{:else}
			<div class="p-4">
				<DataTable data={jobs} columns={jobColumns} />
			</div>
		{/if}
	</div>
</div>
