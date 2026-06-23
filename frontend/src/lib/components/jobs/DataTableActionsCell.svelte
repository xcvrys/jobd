<script lang="ts">
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import { Button } from '$lib/components/ui/button';
	import EllipsisIcon from '@lucide/svelte/icons/ellipsis';
	import type { Status } from '$lib/types';
	import { ALL_STATUSES } from '$lib/constants';

	let {
		hash,
		status,
		onStatusChange,
		onDelete,
		onReanalyze
	}: {
		hash: string;
		status: Status;
		onStatusChange: (hash: string, status: Status) => void;
		onDelete: (hash: string) => void;
		onReanalyze: (hash: string) => void;
	} = $props();
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<Button {...props} variant="ghost" size="icon" class="h-7 w-7">
				<EllipsisIcon size={14} />
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="end" class="overflow-visible">
		<DropdownMenu.Sub>
			<DropdownMenu.SubTrigger>Set status</DropdownMenu.SubTrigger>
			<DropdownMenu.SubContent side="left" sideOffset={2}>
				<DropdownMenu.RadioGroup
					value={status}
					onValueChange={(v) => onStatusChange(hash, v as Status)}
				>
					{#each ALL_STATUSES as s (s.value)}
						<DropdownMenu.RadioItem value={s.value}>{s.label}</DropdownMenu.RadioItem>
					{/each}
				</DropdownMenu.RadioGroup>
			</DropdownMenu.SubContent>
		</DropdownMenu.Sub>
		<DropdownMenu.Separator />
		<DropdownMenu.Item onclick={() => onReanalyze(hash)}>Reanalyze</DropdownMenu.Item>
		<DropdownMenu.Separator />
		<DropdownMenu.Item
			class="text-destructive focus:text-destructive"
			onclick={() => onDelete(hash)}
		>
			Delete
		</DropdownMenu.Item>
	</DropdownMenu.Content>
</DropdownMenu.Root>
