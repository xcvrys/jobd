<script lang="ts" generics="TData, TValue">
	import { type ColumnDef, getCoreRowModel, type VisibilityState } from '@tanstack/table-core';
	import { createSvelteTable, FlexRender } from '$lib/components/ui/data-table/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import * as Empty from '$lib/components/ui/empty';
	import { Button } from '../ui/button';

	const SORTABLE = new Set(['title', 'company', 'ai_score', 'discovered_at']);

	type DataTableProps<TData, TValue> = {
		columns: ColumnDef<TData, TValue>[];
		data: TData[];
		columnVisibility?: VisibilityState;
		sortField?: string;
		sortOrder?: 'asc' | 'desc' | '';
		onsort?: (field: string, order: string) => void;
		selectedId?: string;
		getRowId?: (row: TData) => string;
		onRowClick?: (row: TData) => void;
	};

	let {
		data,
		columns,
		columnVisibility = {},
		sortField = '',
		sortOrder = '',
		onsort,
		selectedId,
		getRowId,
		onRowClick
	}: DataTableProps<TData, TValue> = $props();

	function handleHeaderClick(colId: string) {
		if (!SORTABLE.has(colId) || !onsort) return;
		if (sortField !== colId) {
			onsort(colId, 'asc');
		} else if (sortOrder === 'asc') {
			onsort(colId, 'desc');
		} else {
			onsort('', '');
		}
	}

	function sortIndicator(colId: string): string {
		if (sortField !== colId) return '';
		return sortOrder === 'asc' ? ' ↑' : ' ↓';
	}

	const table = createSvelteTable({
		get data() {
			return data;
		},
		get columns() {
			return columns;
		},
		state: {
			get columnVisibility() {
				return columnVisibility;
			}
		},
		onColumnVisibilityChange: () => {},
		getCoreRowModel: getCoreRowModel()
	});
</script>

<table class="w-full caption-bottom text-xs">
	<Table.Header class="sticky top-0 z-10 bg-background/80 backdrop-blur-sm [&_tr]:border-none">
		{#each table.getHeaderGroups() as headerGroup (headerGroup.id)}
			<Table.Row>
				{#each headerGroup.headers as header (header.id)}
					<Table.Head
						class="h-12 relative after:absolute after:bottom-0 after:left-0 after:right-0 after:h-[1px] after:bg-border"
						colspan={header.colSpan}
						aria-sort={SORTABLE.has(header.column.id)
							? sortField === header.column.id
								? sortOrder === 'asc'
									? 'ascending'
									: 'descending'
								: 'none'
							: undefined}
					>
						{#if !header.isPlaceholder}
							{#if SORTABLE.has(header.column.id)}
								<Button
									variant="ghost"
									type="button"
									class="-ml-2 px-2"
									onclick={() => handleHeaderClick(header.column.id)}
								>
									<FlexRender
										content={header.column.columnDef.header}
										context={header.getContext()}
									/>
									<span class="text-muted-foreground text-xs" aria-hidden="true">
										{sortIndicator(header.column.id)}
									</span>
								</Button>
							{:else}
								<FlexRender
									content={header.column.columnDef.header}
									context={header.getContext()}
								/>
							{/if}
						{/if}
					</Table.Head>
				{/each}
			</Table.Row>
		{/each}
	</Table.Header>
	<Table.Body>
		{#each table.getRowModel().rows as row (row.id)}
			<Table.Row
				data-state={row.getIsSelected() && 'selected'}
				class="h-12 {onRowClick ? 'cursor-pointer' : ''} {getRowId &&
				getRowId(row.original) === selectedId
					? 'bg-muted'
					: ''}"
				onclick={() => onRowClick?.(row.original)}
			>
				{#each row.getVisibleCells() as cell (cell.id)}
					<Table.Cell>
						<FlexRender content={cell.column.columnDef.cell} context={cell.getContext()} />
					</Table.Cell>
				{/each}
			</Table.Row>
		{:else}
			<Table.Row>
				<Table.Cell colspan={columns.length} class="h-48 text-center">
					<Empty.Root>
						<Empty.Header>
							<Empty.Title>No jobs yet</Empty.Title>
							<Empty.Description>Run your first scan or wait for schedule.</Empty.Description>
						</Empty.Header>
						<Empty.Content></Empty.Content>
					</Empty.Root>
				</Table.Cell>
			</Table.Row>
		{/each}
	</Table.Body>
</table>
