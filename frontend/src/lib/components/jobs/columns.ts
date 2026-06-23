import { renderComponent } from '$lib/components/ui/data-table';
import type { ColumnDef } from '@tanstack/table-core';
import type { Job, Status } from '$lib/types';
import DataTableLinkCell from '$lib/components/jobs/DataTableLinkCell.svelte';
import DataTableBadgeCell from '$lib/components/jobs/DataTableBadgeCell.svelte';
import DataTableDateCell from '$lib/components/jobs/DataTableDateCell.svelte';
import DataTableActionsCell from '$lib/components/jobs/DataTableActionsCell.svelte';

export type { Job, Status } from '$lib/types';

export const hidableColumns = [
	{ id: 'hash', label: 'Hash' },
	{ id: 'company', label: 'Company' },
	{ id: 'url', label: 'Source URL' },
	{ id: 'status', label: 'Status' },
	{ id: 'ai_score', label: 'AI Score' },
	{ id: 'discovered_at', label: 'Discovered At' }
] as const;

export function createColumns(
	onStatusChange: (hash: string, status: Status) => void,
	onDelete: (hash: string) => void,
	onReanalyze: (hash: string) => void
): ColumnDef<Job>[] {
	return [
		{ id: 'hash', accessorKey: 'hash' },
		{ id: 'title', accessorKey: 'title', header: 'Title', enableHiding: false },
		{ id: 'company', accessorKey: 'company', header: 'Company' },
		{
			id: 'url',
			accessorKey: 'url',
			header: 'Source URL',
			cell: ({ row }) => renderComponent(DataTableLinkCell, { url: row.original.url })
		},
		{
			id: 'status',
			accessorKey: 'status',
			header: 'Status',
			cell: ({ row }) => renderComponent(DataTableBadgeCell, { content: row.original.status })
		},
		{ id: 'ai_score', accessorKey: 'ai_score', header: 'AI Score' },
		{
			id: 'discovered_at',
			accessorKey: 'discovered_at',
			header: 'Discovered At',
			cell: ({ row }) => renderComponent(DataTableDateCell, { content: row.original.discovered_at })
		},
		{
			id: 'actions',
			enableHiding: false,
			cell: ({ row }) =>
				renderComponent(DataTableActionsCell, {
					hash: row.original.hash,
					status: row.original.status,
					onStatusChange,
					onDelete,
					onReanalyze
				})
		}
	];
}
