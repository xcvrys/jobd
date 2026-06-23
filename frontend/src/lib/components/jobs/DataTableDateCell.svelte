<script lang="ts">
	import { formatDateShort } from '$lib/utils';

	let { content }: { content: string } = $props();
</script>

<span>{formatDateShort(content)}</span>
