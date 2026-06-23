<script lang="ts">
	import { Badge } from '$lib/components/ui/badge';
	import type { BadgeVariant } from '$lib/components/ui/badge/badge.svelte';
	import type { Status } from '$lib/types';
	import { STATUS_BADGE_VARIANTS } from '$lib/constants';

	let { content }: { content: Status } = $props();

	const variant = $derived(STATUS_BADGE_VARIANTS[content] as BadgeVariant);
</script>

<Badge {variant}>{content}</Badge>
