<script lang="ts">
	import * as Card from '$lib/components/ui/card/index';
	import ShaderCanvas from '$lib/components/shader-canvas.svelte';
	import type { Snippet } from 'svelte';

	let {
		title,
		shaderStatus = undefined,
		headerRight,
		children
	}: {
		title: string;
		shaderStatus?: 'idle' | 'running' | 'error';
		headerRight?: Snippet;
		children: Snippet;
	} = $props();
</script>

<div class="px-1 pb-2">
	<Card.Root
		class="relative p-3 flex flex-col justify-between overflow-hidden min-h-[132px] shadow-md border-primary/10"
	>
		{#if shaderStatus !== undefined}
			<ShaderCanvas class="absolute inset-0 z-0" status={shaderStatus} />
			<div
				class="absolute inset-0 z-0 bg-linear-to-b from-background/60 via-transparent to-background/60 pointer-events-none"
			></div>
		{/if}

		<div class="relative z-10 flex items-center justify-between">
			<span
				class="text-xs font-semibold uppercase text-foreground drop-shadow-md group-data-[collapsible=icon]:hidden"
			>
				{title}
			</span>
			{#if headerRight}
				{@render headerRight()}
			{/if}
		</div>

		<div class="relative z-10 flex flex-col justify-between flex-1">
			{@render children()}
		</div>
	</Card.Root>
</div>
