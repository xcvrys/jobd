<script lang="ts">
	import { page } from '$app/state';
	import { replaceState } from '$app/navigation';
	import { SvelteURLSearchParams } from 'svelte/reactivity';
	import { createColumns } from '$lib/components/jobs/columns';
	import type { Job } from '$lib/components/jobs/columns';
	import DataTable from '$lib/components/jobs/data-table.svelte';
	import JobDetailPanel from '$lib/components/jobs/JobDetailPanel.svelte';
	import type { PageData } from './$types';
	import { JobsFilters } from '$lib/components/jobs/jobs-filters.svelte';
	import { JobsState } from '$lib/components/jobs/jobs-state.svelte';
	import JobsHeader from '$lib/components/jobs/jobs-header.svelte';
	import JobsFiltersPanel from '$lib/components/jobs/jobs-filters-panel.svelte';
	import { getEventStore } from '$lib/stores/events.svelte.js';
	import * as Resizable from '$lib/components/ui/resizable';

	const events = getEventStore();

	let { data }: { data: PageData } = $props();

	// svelte-ignore state_referenced_locally
	const jobsState = new JobsState(data.jobs, data.columnVisibility || {});
	const filters = new JobsFilters();

	const columns = createColumns(
		jobsState.onStatusChange,
		jobsState.onDelete,
		jobsState.onReanalyze
	);

	let scrollContainer = $state<HTMLDivElement | undefined>(undefined);
	let sentinel = $state<HTMLDivElement | undefined>(undefined);

	let loadingSelectedHash = $state<string | null>(null);

	$effect(() => {
		jobsState.updateJobs(data.jobs);
	});

	let lastHandledSelectedHash = $state<string | null>(null);

	// Initial load sync from data.selectedHash (server-provided)
	$effect(() => {
		if (
			data.selectedHash &&
			data.selectedHash !== lastHandledSelectedHash &&
			!loadingSelectedHash
		) {
			lastHandledSelectedHash = data.selectedHash;
			const j = jobsState.jobs.find((x) => x.hash === data.selectedHash);
			if (j) {
				jobsState.selectedJob = j;
			} else {
				loadingSelectedHash = data.selectedHash;
				fetch(`/api/v1/jobs/${data.selectedHash}`)
					.then((res) => (res.ok ? res.json() : null))
					.then((job) => {
						if (loadingSelectedHash === data.selectedHash) {
							if (job) {
								jobsState.jobs = [job, ...jobsState.jobs];
								jobsState.selectedJob = job;
							} else {
								const params = new SvelteURLSearchParams(page.url.searchParams);
								params.delete('selected');
								// eslint-disable-next-line svelte/no-navigation-without-resolve
								replaceState(`${page.url.pathname}?${params.toString()}`, page.state);
							}
						}
					})
					.catch(() => {
						if (loadingSelectedHash === data.selectedHash) {
							const params = new SvelteURLSearchParams(page.url.searchParams);
							params.delete('selected');
							// eslint-disable-next-line svelte/no-navigation-without-resolve
							replaceState(`${page.url.pathname}?${params.toString()}`, page.state);
						}
					})
					.finally(() => {
						if (loadingSelectedHash === data.selectedHash) {
							loadingSelectedHash = null;
						}
					});
			}
		}
	});

	// Sync local state TO URL silently
	$effect(() => {
		const currentSelected = page.url.searchParams.get('selected') || '';
		const desiredSelected = jobsState.selectedJob?.hash || '';
		if (currentSelected !== desiredSelected && !loadingSelectedHash) {
			const params = new SvelteURLSearchParams(page.url.searchParams);
			if (desiredSelected) params.set('selected', desiredSelected);
			else params.delete('selected');
			// eslint-disable-next-line svelte/no-navigation-without-resolve
			replaceState(`${page.url.pathname}?${params.toString()}`, page.state);
		}
	});

	$effect(() => {
		if (events.jobUpdates.length === 0) return;

		const updates = events.jobUpdates.splice(0);
		const updatesByHash = new Map(updates.map((u) => [u.hash, u]));

		// In-place surgical updates, should be much faster in Svelte 5 and preserve object identity
		for (const j of jobsState.jobs) {
			const u = updatesByHash.get(j.hash);
			if (u) {
				j.ai_score = u.ai_score;
				j.ai_summary = u.ai_summary;
			}
		}

		if (jobsState.selectedJob) {
			const u = updatesByHash.get(jobsState.selectedJob.hash);
			if (u) {
				jobsState.selectedJob.ai_score = u.ai_score;
				jobsState.selectedJob.ai_summary = u.ai_summary;
			}
		}
	});

	$effect(() => {
		if (!sentinel || !scrollContainer) return;
		const observer = new IntersectionObserver(
			(entries) => {
				if (entries[0].isIntersecting && jobsState.hasMore && !jobsState.loadingMore)
					jobsState.loadMore();
			},
			{ root: scrollContainer, rootMargin: '200px' }
		);
		observer.observe(sentinel);
		return () => observer.disconnect();
	});
</script>

<section class="p-4 flex-1 flex flex-col min-h-0 min-w-0">
	<h1 class="text-2xl font-bold mb-8">Jobs</h1>

	<JobsHeader {filters} {jobsState} />
	<JobsFiltersPanel {filters} />

	<div class="flex-1 min-h-0 min-w-0 border rounded-md overflow-hidden relative flex">
		<Resizable.PaneGroup direction="horizontal" autoSaveId="jobs-layout-v2">
			<Resizable.Pane defaultSize={100} minSize={30}>
				<div class="flex-1 min-w-0 flex flex-col h-full relative">
					<div bind:this={scrollContainer} class="h-full overflow-auto">
						<DataTable
							data={jobsState.jobs}
							{columns}
							columnVisibility={jobsState.columnVisibility}
							sortField={filters.sortField}
							sortOrder={filters.sortOrder}
							onsort={filters.handleSort}
							selectedId={jobsState.selectedJob?.hash}
							getRowId={(job: Job) => job.hash}
							onRowClick={(job: Job) => {
								if (job.hash !== jobsState.selectedJob?.hash) {
									jobsState.selectedJob = job;
								}
							}}
						/>

						<div bind:this={sentinel} class="h-1 w-full"></div>

						{#if jobsState.loadingMore}
							<p class="py-4 text-center text-sm text-muted-foreground">Loading more…</p>
						{/if}

						{#if !jobsState.hasMore && jobsState.jobs.length > 0}
							<p class="py-4 text-center text-sm text-muted-foreground">
								{jobsState.jobs.length} jobs total
							</p>
						{/if}
					</div>
				</div>
			</Resizable.Pane>

			{#if jobsState.selectedJob || loadingSelectedHash}
				<Resizable.Handle withHandle class="hidden sm:flex" />
				<Resizable.Pane
					defaultSize={40}
					minSize={20}
					maxSize={80}
					class="flex-shrink-0 absolute sm:static inset-0 z-10 sm:z-auto bg-background flex flex-col"
				>
					<div class="flex-1 min-w-0 h-full overflow-hidden relative sm:border-l">
						{#if loadingSelectedHash}
							<div
								class="absolute inset-0 flex flex-col items-center justify-center gap-4 text-muted-foreground p-8 text-center bg-background z-10"
							>
								<div class="h-8 w-8 animate-spin rounded-full border-b-2 border-primary"></div>
								<p class="text-sm">Loading job details...</p>
								<button
									class="text-xs text-primary hover:underline mt-2"
									onclick={() => {
										loadingSelectedHash = null;
										const params = new SvelteURLSearchParams(page.url.searchParams);
										params.delete('selected');
										// eslint-disable-next-line svelte/no-navigation-without-resolve
										replaceState(`${page.url.pathname}?${params.toString()}`, page.state);
									}}>Cancel</button
								>
							</div>
						{:else if jobsState.selectedJob}
							<JobDetailPanel
								job={jobsState.selectedJob}
								onclose={() => {
									jobsState.selectedJob = null;
								}}
								onStatusChange={jobsState.onStatusChange}
								onDelete={jobsState.onDelete}
								onReanalyze={jobsState.onReanalyze}
							/>
						{/if}
					</div>
				</Resizable.Pane>
			{/if}
		</Resizable.PaneGroup>
	</div>
</section>
