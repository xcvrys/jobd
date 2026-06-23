<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import X from '@lucide/svelte/icons/x';
	import * as Tooltip from '$lib/components/ui/tooltip';
	import { cn } from '$lib/utils';

	let {
		items,
		onremove,
		class: className
	}: { items: string[]; onremove: (item: string) => void; class?: string } = $props();

	let spanEls = $state<(HTMLSpanElement | null)[]>([]);
	let truncated = $derived(spanEls.map((el) => !!el && el.scrollWidth > el.clientWidth));
</script>

<div class={cn('flex flex-wrap gap-1.5 min-h-7', className)}>
	{#each items as item, i (item)}
		<Tooltip.Root disabled={!truncated[i]}>
			<Tooltip.Trigger>
				{#snippet child({ props })}
					<Button class="max-w-full" {...props} onclick={() => onremove(item)}>
						<span class="min-w-0 truncate" bind:this={spanEls[i]}>{item}</span>
						<X />
					</Button>
				{/snippet}
			</Tooltip.Trigger>
			<Tooltip.Content>
				<p class="break-all">{item}</p>
			</Tooltip.Content>
		</Tooltip.Root>
	{/each}
</div>
