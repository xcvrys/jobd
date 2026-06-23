<script lang="ts">
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import Play from '@lucide/svelte/icons/play';
	import Square from '@lucide/svelte/icons/square';
	import { getEventStore } from '$lib/stores/events.svelte.js';
	import { toast } from 'svelte-sonner';
	import { enhance } from '$app/forms';
	import ModuleCard from './module-card.svelte';

	const events = getEventStore();
</script>

<ModuleCard title="Scraping" shaderStatus={events.status}>
	<div class="flex justify-between items-center mt-auto">
		<Badge class="text-md px-2.5 bg-background/80 backdrop-blur-sm shadow-sm" variant="outline"
			>{events.status}</Badge
		>
		<form
			method="POST"
			action="/?/toggleScan"
			use:enhance={() => {
				return async ({ result }) => {
					if (result.type === 'failure') {
						const data = result.data as Record<string, unknown> | undefined;
						const errorMsg =
							data && typeof data.error === 'string' ? data.error : 'Failed to toggle scan';
						toast.error(errorMsg);
					} else if (result.type === 'error') {
						toast.error(result.error?.message || 'An unexpected error occurred');
					}
				};
			}}
		>
			<input
				type="hidden"
				name="intent"
				value={events.status === 'running' ? 'stop' : 'start'}
			/>
			<Button size="sm" type="submit" class="hover:bg-primary cursor-pointer shadow-sm">
				{#if events.status === 'running'}
					<Square class="mr-1 h-3 w-3" /> Stop
				{:else}
					<Play class="mr-1 h-3 w-3" /> Run
				{/if}
			</Button>
		</form>
	</div>
</ModuleCard>
