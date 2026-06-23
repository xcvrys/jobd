<script lang="ts">
	import Input from '$lib/components/ui/input/input.svelte';
	import { Button } from '$lib/components/ui/button';
	import { Toggle } from '$lib/components/ui/toggle';
	import * as Select from '$lib/components/ui/select';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import BrainIcon from '@lucide/svelte/icons/brain';
	import Columns3Icon from '@lucide/svelte/icons/columns-3';
	import { hidableColumns } from './columns';
	import type { JobsFilters } from './jobs-filters.svelte';
	import type { JobsState } from './jobs-state.svelte';

	let { filters, jobsState }: { filters: JobsFilters; jobsState: JobsState } = $props();

	type SortEntry =
		| { kind: 'item'; value: string; label: string }
		| { kind: 'separator' }
		| { kind: 'group'; label: string; items: { value: string; label: string }[] };

	const SORT_OPTIONS: SortEntry[] = [
		{ kind: 'item', value: 'default', label: 'Default' },
		{ kind: 'separator' },
		{
			kind: 'group',
			label: 'Discovered',
			items: [
				{ value: 'discovered_at:desc', label: 'Newest first' },
				{ value: 'discovered_at:asc', label: 'Oldest first' }
			]
		},
		{ kind: 'separator' },
		{
			kind: 'group',
			label: 'Title',
			items: [
				{ value: 'title:asc', label: 'A to Z' },
				{ value: 'title:desc', label: 'Z to A' }
			]
		},
		{ kind: 'separator' },
		{
			kind: 'group',
			label: 'Company',
			items: [
				{ value: 'company:asc', label: 'A to Z' },
				{ value: 'company:desc', label: 'Z to A' }
			]
		},
		{ kind: 'separator' },
		{
			kind: 'group',
			label: 'AI Score',
			items: [
				{ value: 'ai_score:desc', label: 'High to Low' },
				{ value: 'ai_score:asc', label: 'Low to High' }
			]
		}
	];

	const sortItems = SORT_OPTIONS.flatMap((entry) =>
		entry.kind === 'item'
			? [{ value: entry.value, label: entry.label }]
			: entry.kind === 'group'
				? entry.items
				: []
	);
</script>

<div class="flex flex-wrap items-center gap-2 mb-2">
	<Input
		type="search"
		placeholder="Search by title"
		value={filters.titleInput}
		oninput={filters.handleTitleInput}
		class="w-full min-w-0 sm:w-64"
	/>

	<div class="flex flex-wrap items-center gap-2">
		<div class="relative">
			<Toggle
				variant="outline"
				bind:pressed={filters.filtersOpen}
				class="capitalize cursor-pointer"
			>
				Filters
			</Toggle>
			{#if filters.activeFilterCount > 0}
				<span
					class="absolute -top-1.5 -right-1.5 flex h-4 w-4 items-center justify-center rounded-full bg-primary text-[10px] font-bold text-primary-foreground"
				>
					{filters.activeFilterCount}
				</span>
			{/if}
		</div>

		<Select.Root
			type="single"
			value={filters.sortSelectValue}
			onValueChange={filters.handleSortChange}
			items={sortItems}
		>
			<Select.Trigger class="w-36">
				<Select.Value placeholder="Sort" />
			</Select.Trigger>
			<Select.Content>
				{#each SORT_OPTIONS as entry, i (i)}
					{#if entry.kind === 'item'}
						<Select.Item value={entry.value}>{entry.label}</Select.Item>
					{:else if entry.kind === 'separator'}
						<Select.Separator />
					{:else if entry.kind === 'group'}
						<Select.Group>
							<Select.Label>{entry.label}</Select.Label>
							{#each entry.items as item (item.value)}
								<Select.Item value={item.value}>{item.label}</Select.Item>
							{/each}
						</Select.Group>
					{/if}
				{/each}
			</Select.Content>
		</Select.Root>

		<Button
			variant="outline"
			class="gap-2"
			onclick={jobsState.onReanalyzeMissing}
			disabled={jobsState.reanalyzingMissing}
		>
			<BrainIcon size={16} />
			Reanalyze missing
		</Button>

		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="outline" class="gap-2">
						<Columns3Icon size={16} />
						Columns
					</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="end">
				<DropdownMenu.Label>Toggle columns</DropdownMenu.Label>
				<DropdownMenu.Separator />
				{#each hidableColumns as col (col.id)}
					<DropdownMenu.CheckboxItem
						checked={jobsState.columnVisibility[col.id] ?? true}
						onCheckedChange={() => jobsState.toggleColumn(col.id)}
					>
						{col.label}
					</DropdownMenu.CheckboxItem>
				{/each}
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</div>
</div>
