<script lang="ts">
	import { Separator } from '$lib/components/ui/separator';
	import AiSection from '$lib/components/settings/ai-section.svelte';
	import ScrapingSection from '$lib/components/settings/scraping-section.svelte';
	import ScheduleSection from '$lib/components/settings/schedule-section.svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();
</script>

<div class="mx-auto max-w-7xl p-4 md:p-8">
	<h1 class="mb-4 text-2xl font-bold md:mb-8">Settings</h1>

	<div id="ai" class="scroll-mt-16">
		<AiSection data={data.aiForm} />
	</div>

	<div id="scraping" class="scroll-mt-16">
		<ScrapingSection data={data.scrapingForm} />
	</div>

	<Separator />

	<div id="schedule" class="scroll-mt-16">
		<ScheduleSection data={data.scheduleForm} />
	</div>
</div>
