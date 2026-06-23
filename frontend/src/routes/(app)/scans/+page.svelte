<script lang="ts">
	import * as Accordion from '$lib/components/ui/accordion';
	import * as Table from '$lib/components/ui/table';
	import { SvelteMap } from 'svelte/reactivity';
	import type { Scrape } from '$lib/types';
	import type { PageData } from './$types';
	import { formatRelative } from '$lib/utils';
	import * as Empty from '$lib/components/ui/empty';
	import ScrapeRow from '$lib/components/scans/scrape-row.svelte';
	import ScrapeDetailPanel from '$lib/components/scans/ScrapeDetailPanel.svelte';

	let { data }: { data: PageData } = $props();

	let selectedScrape = $state<Scrape | null>(null);

	type ScanGroup = {
		trigger_id: string;
		started_at: string;
		scrapes: Scrape[];
		total_new: number;
	};

	function groupScrapes(scrapes: Scrape[]): ScanGroup[] {
		const map = new SvelteMap<string, Scrape[]>();
		for (const s of scrapes) {
			const group = map.get(s.trigger_id) ?? [];
			group.push(s);
			map.set(s.trigger_id, group);
		}
		return [...map.entries()]
			.map(([trigger_id, items]) => ({
				trigger_id,
				started_at: items.reduce(
					(min, s) => (s.started_at < min ? s.started_at : min),
					items[0].started_at
				),
				scrapes: [...items].sort((a, b) => a.scraper_id.localeCompare(b.scraper_id)),
				total_new: items.reduce((sum, s) => sum + s.jobs_new, 0)
			}))
			.sort((a, b) => b.started_at.localeCompare(a.started_at));
	}

	const groups = $derived(groupScrapes(data.scrapes));
</script>

<section class="p-4 flex-1 flex flex-col min-h-0">
	<h1 class="text-2xl font-bold mb-8">Scan History</h1>

	{#if groups.length === 0}
		<Empty.Root>
			<Empty.Header>
				<Empty.Title>No scans yet</Empty.Title>
				<Empty.Description>Run your first scan or wait for schedule.</Empty.Description>
			</Empty.Header>
			<Empty.Content></Empty.Content>
		</Empty.Root>
	{:else}
		<div class="flex-1 min-h-0 flex gap-0 border rounded-md overflow-hidden relative">
			<div class="flex-1 min-h-0 overflow-auto">
				<Accordion.Root type="multiple" class="border-0">
					{#each groups as group (group.trigger_id)}
						<Accordion.Item value={group.trigger_id} class="border-b">
							<Accordion.Trigger class="px-4 py-3 text-sm hover:no-underline">
								<span class="flex flex-1 items-center gap-2 overflow-hidden">
									<span class="font-medium whitespace-nowrap"
										>{formatRelative(group.started_at)}</span
									>
									<span
										class="ml-auto text-muted-foreground text-xs mr-3 whitespace-nowrap shrink-0"
									>
										{group.total_new} new job{group.total_new !== 1 ? 's' : ''}
									</span>
								</span>
							</Accordion.Trigger>
							<Accordion.Content class="p-0">
								<div class="-mx-2 border-t">
									<Table.Root>
										<Table.Header>
											<Table.Row>
												<Table.Head class="pl-20">Scraper</Table.Head>
												<Table.Head>Status</Table.Head>
												<Table.Head>Found</Table.Head>
												<Table.Head>New</Table.Head>
												<Table.Head>Error</Table.Head>
											</Table.Row>
										</Table.Header>
										<Table.Body>
											{#each group.scrapes as scrape (scrape.id)}
												<ScrapeRow
													{scrape}
													scraperName={data.scraperNames[scrape.scraper_id] ?? scrape.scraper_id}
													isSelected={selectedScrape?.id === scrape.id}
													onclick={() => (selectedScrape = scrape)}
												/>
											{/each}
										</Table.Body>
									</Table.Root>
								</div>
							</Accordion.Content>
						</Accordion.Item>
					{/each}
				</Accordion.Root>
			</div>

			{#if selectedScrape}
				<ScrapeDetailPanel
					scraperName={data.scraperNames[selectedScrape.scraper_id] ?? selectedScrape.scraper_id}
					jobs={data.jobsByScrape[selectedScrape.id] ?? []}
					onclose={() => (selectedScrape = null)}
				/>
			{/if}
		</div>
	{/if}
</section>
