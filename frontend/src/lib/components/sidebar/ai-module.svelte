<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import { Badge } from '$lib/components/ui/badge';
	import { toast } from 'svelte-sonner';
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import RefreshCw from '@lucide/svelte/icons/refresh-cw';
	import { getEventStore } from '$lib/stores/events.svelte.js';
	import ModuleCard from './module-card.svelte';

	const events = getEventStore();

	let loading = $state(false);
	let aiEnabled = $derived(page.data.config?.ai_enabled ?? false);
	let aiFormElement: HTMLFormElement;

	async function refreshAll() {
		loading = true;
		try {
			const [resRetry, resMissing] = await Promise.all([
				fetch('/api/v1/ai/queue/retry', { method: 'POST' }),
				fetch('/api/v1/ai/reanalyze-missing', { method: 'POST' })
			]);

			let queued = 0;
			if (resMissing.ok) {
				const data = await resMissing.json();
				queued = data.enqueued ?? data.queued ?? 0;
			}

			if (resRetry.ok && resMissing.ok) {
				toast.success(`Queued ${queued} missing jobs & retrying errors`);
			} else {
				toast.error('Failed to refresh queue completely');
			}
		} finally {
			loading = false;
		}
	}
</script>

<ModuleCard title="AI Engine">
	{#snippet headerRight()}
		{#if events.aiQueueStatus.active > 0}
			<Badge
				variant="outline"
				class="h-5 px-1.5 gap-1 bg-primary/10 text-primary border-primary/20 group-data-[collapsible=icon]:hidden"
			>
				<RefreshCw class="h-3 w-3 animate-spin" />
				<span class="text-[10px] uppercase font-bold leading-none mt-px animate-pulse"
					>{events.aiQueueStatus.active} Active</span
				>
			</Badge>
		{/if}
	{/snippet}

	<div class="grid grid-cols-3 gap-2 text-center">
		<div class="flex flex-col">
			<span class="text-[10px] text-muted-foreground uppercase">Pending</span>
			<span class="text-lg font-bold {events.aiQueueStatus.pending > 0 ? 'text-primary' : ''}">
				{events.aiQueueStatus.pending}
			</span>
		</div>
		<div class="flex flex-col">
			<span class="text-[10px] text-muted-foreground uppercase">Errors</span>
			<span class="text-lg font-bold {events.aiQueueStatus.errors > 0 ? 'text-destructive' : ''}">
				{events.aiQueueStatus.errors}
			</span>
		</div>
		<div class="flex flex-col">
			<span class="text-[10px] text-muted-foreground uppercase">Missing</span>
			<span class="text-lg font-bold">{events.aiQueueStatus.missing}</span>
		</div>
	</div>

	<div class="flex gap-1.5 mt-auto pt-2">
		<Button
			variant="outline"
			size="sm"
			class="flex-1 h-7 text-xs px-1"
			onclick={refreshAll}
			disabled={(events.aiQueueStatus.errors === 0 && events.aiQueueStatus.missing === 0) ||
				loading}
			title="Retry Failed & Queue Missing"
		>
			<RefreshCw class="h-3 w-3 {loading ? 'animate-spin' : ''}" />
		</Button>

		<form
			method="POST"
			action="/settings?/toggleAi"
			bind:this={aiFormElement}
			class="flex-1 flex"
			use:enhance={() => {
				const previousState = aiEnabled;
				aiEnabled = !aiEnabled;
				return async ({ result }) => {
					if (result.type !== 'success') {
						aiEnabled = previousState;
						if (result.type === 'failure' && result.data && typeof result.data.error === 'string') {
							toast.error(result.data.error);
						} else {
							toast.error('Failed to update AI setting');
						}
					}
				};
			}}
		>
			<input type="hidden" name="ai_enabled" value={(!aiEnabled).toString()} />
			<Button
				type="submit"
				variant={aiEnabled ? 'outline' : 'default'}
				class="w-full h-7 px-1 text-xs transition-colors"
			>
				{aiEnabled ? 'Disable' : 'Enable'}
			</Button>
		</form>
	</div>
</ModuleCard>
