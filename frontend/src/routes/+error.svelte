<script lang="ts">
	import { page } from '$app/state';

	import * as Empty from '$lib/components/ui/empty/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { resolve } from '$app/paths';
	import { goto } from '$app/navigation';
</script>

<section class="w-full h-full flex items-center justify-center">
	<Empty.Root>
		<Empty.Header>
			<Empty.Title class="text-xl">
				<a
					class="cursor-pointer underline decoration-dashed"
					target="_blank"
					href="https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/{page.status}"
				>
					{page.status}
				</a>

				{page.error?.message}
			</Empty.Title>
			<Empty.Description>
				Something went wrong. Check the app logs for more details.
			</Empty.Description>
		</Empty.Header>
		<Empty.Content class="flex gap-2 justify-center">
			<Button variant="outline" size="sm" onclick={() => window.location.reload()}>Retry</Button>
			<Button size="sm" onclick={() => goto(resolve('/'))}>Go Home</Button>
		</Empty.Content>
	</Empty.Root>
</section>
