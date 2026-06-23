<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		title,
		description,
		titleExtra
	}: {
		title: string;
		description: string;
		titleExtra?: Snippet;
	} = $props();
</script>

<header class="px-6 pb-4 pt-6">
	<h2 class="mt-1 text-lg font-semibold">
		{title}
		{@render titleExtra?.()}
	</h2>
	<p class="mt-0.5 text-sm text-muted-foreground">{description}</p>
</header>
