<script lang="ts">
	import { getContext } from 'svelte';
	import type { SuperForm } from 'sveltekit-superforms';
	import type { SetupData } from '../../../routes/onboarding/schema';
	import * as Field from '$lib/components/ui/field';
	import ScraperCard from '$lib/components/settings/scraper-card.svelte';
	import StepHeader from './step-header.svelte';
	import type { ScraperMeta } from '$lib/types';

	const sf = getContext<SuperForm<SetupData>>('onboarding_sf');
	const { form } = sf;
	const scrapers = getContext<ScraperMeta[]>('onboarding_scrapers');
	const getScraperErrors = getContext<() => Record<string, Record<string, string>>>(
		'onboarding_scraper_errors'
	);
</script>

<StepHeader title="Scrapers" description="Sources to scrape jobs from. Enable at least one." />
<div class="flex flex-col gap-2 px-6 pb-6">
	<Field.Set>
		<Field.Group>
			{#each scrapers as meta (meta.id)}
				<ScraperCard
					{meta}
					values={$form.scrapers[meta.id] ?? { enabled: false }}
					onchange={(v) => ($form.scrapers = { ...$form.scrapers, [meta.id]: v })}
					errors={getScraperErrors()[meta.id] ?? {}}
				/>
			{/each}
		</Field.Group>
	</Field.Set>
</div>
