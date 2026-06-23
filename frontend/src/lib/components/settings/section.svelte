<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Button } from '$lib/components/ui/button';

	let {
		title,
		description,
		children,
		tainted,
		submitting,
		onreset
	}: {
		title: string;
		description: string;
		children: Snippet;
		tainted?: boolean;
		submitting?: boolean;
		onreset?: () => void;
	} = $props();
</script>

<div class="grid grid-cols-1 gap-6 py-6 md:grid-cols-[2fr_3fr] md:gap-16 md:py-8">
	<div>
		<h2 class="text-base font-semibold">{title}</h2>
		<p class="mt-1 text-sm text-muted-foreground">{description}</p>
	</div>
	<div class="flex flex-col gap-4">
		{@render children()}
		{#if onreset !== undefined}
			<div class="flex gap-2">
				<Button
					variant={tainted ? 'default' : 'outline'}
					type="submit"
					disabled={submitting || !tainted}>Save</Button
				>
				<Button variant="ghost" type="button" disabled={!tainted} onclick={onreset}>Reset</Button>
			</div>
		{/if}
	</div>
</div>
