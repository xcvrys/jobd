<script lang="ts">
	import Input from '$lib/components/ui/input/input.svelte';
	import { Button } from '$lib/components/ui/button';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import Slider from '$lib/components/ui/slider/slider.svelte';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import X from '@lucide/svelte/icons/x';
	import type { JobsFilters } from './jobs-filters.svelte';

	let { filters }: { filters: JobsFilters } = $props();

	const STATUS_OPTIONS = [
		{ value: '', label: 'All' },
		{ value: 'new', label: 'New' },
		{ value: 'to_apply', label: 'To Apply' },
		{ value: 'applied', label: 'Applied' },
		{ value: 'interviewing', label: 'Interviewing' },
		{ value: 'rejected', label: 'Rejected' },
		{ value: 'dismissed', label: 'Dismissed' }
	];

	let currentStatusLabel = $derived(
		STATUS_OPTIONS.find((o) => o.value === filters.statusValue)?.label ?? 'All'
	);
</script>

{#if filters.filtersOpen}
	<div class="mb-2 flex flex-col sm:flex-row sm:flex-wrap sm:items-end gap-4 rounded-md border p-3">
		<div class="flex flex-col gap-1">
			<span class="text-xs uppercase tracking-wide text-muted-foreground">Company</span>
			<Input
				type="search"
				placeholder="Search company..."
				value={filters.companyInput}
				oninput={filters.handleCompanyInput}
				class="w-full sm:w-50"
			/>
		</div>

		<div class="flex flex-col gap-1">
			<span class="text-xs uppercase tracking-wide text-muted-foreground">Status</span>
			<DropdownMenu.Root>
				<DropdownMenu.Trigger>
					{#snippet child({ props })}
						<Button {...props} variant="outline" class="w-full sm:w-32 justify-between gap-1">
							{currentStatusLabel}
							<ChevronDownIcon size={14} />
						</Button>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.Content>
					<DropdownMenu.RadioGroup
						value={filters.statusValue}
						onValueChange={filters.handleStatusChange}
					>
						{#each STATUS_OPTIONS as opt (opt.value)}
							<DropdownMenu.RadioItem value={opt.value}>{opt.label}</DropdownMenu.RadioItem>
						{/each}
					</DropdownMenu.RadioGroup>
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		</div>

		<div class="flex flex-col gap-1.5">
			<div class="flex items-center justify-between gap-4">
				<span class="text-xs uppercase tracking-wide text-muted-foreground">AI Score</span>
				<span class="text-xs text-muted-foreground tabular-nums">
					{filters.scoreRange[0]}–{filters.scoreRange[1]}
				</span>
			</div>
			<Slider
				type="multiple"
				value={filters.scoreRange}
				onValueChange={filters.handleScoreRangeChange}
				min={0}
				max={10}
				step={1}
				class="w-full sm:w-40 h-7"
			/>
		</div>

		<Button
			variant="ghost"
			class="sm:self-end text-xs text-muted-foreground"
			onclick={filters.clearFilters}
		>
			<X />
			Clear filters
		</Button>
	</div>
{/if}
