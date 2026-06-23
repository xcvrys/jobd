<script lang="ts">
	import { untrack } from 'svelte';
	import { Button } from '$lib/components/ui/button';
	import * as Empty from '$lib/components/ui/empty';
	import { toast } from 'svelte-sonner';
	import { deserialize, applyAction } from '$app/forms';
	import ScriptCard from '$lib/components/scripts/script-card.svelte';
	import type { PageData } from './$types';
	import { Plus, FileCode } from '@lucide/svelte';

	let { data }: { data: PageData } = $props();

	let scraperBaseline = $state<Record<string, Record<string, unknown>>>(
		untrack(() => Object.fromEntries((data.meta || []).map((s) => [s.id, { ...s.values }])))
	);
	let scraperValues = $state<Record<string, Record<string, unknown>>>(
		untrack(() => Object.fromEntries((data.meta || []).map((s) => [s.id, { ...s.values }])))
	);
	let scraperErrors = $state<Record<string, Record<string, string>>>({});
	let scraperSaving = $state<Record<string, boolean>>({});
	let deletedScripts = $state<string[]>([]);

	const visibleScripts = $derived(
		(data.scripts || []).filter((s) => !deletedScripts.includes(s.id))
	);

	const scraperTainted = $derived(
		Object.fromEntries(
			(data.meta || []).map((s) => [
				s.id,
				JSON.stringify(scraperValues[s.id]) !== JSON.stringify(scraperBaseline[s.id])
			])
		)
	);

	async function saveScraperConfig(id: string): Promise<boolean> {
		scraperErrors = { ...scraperErrors, [id]: {} };
		scraperSaving = { ...scraperSaving, [id]: true };
		try {
			const data = new FormData();
			data.append('id', id);
			data.append('config', JSON.stringify($state.snapshot(scraperValues[id])));

			const res = await fetch('?/saveConfig', {
				method: 'POST',
				body: data
			});
			const text = await res.text();
			const result = deserialize(text);

			if (result.type === 'success') {
				const actionData = result.data as
					| { success?: boolean; fields?: Record<string, string>; error?: string }
					| undefined;
				if (actionData?.success) {
					scraperBaseline = { ...scraperBaseline, [id]: { ...$state.snapshot(scraperValues[id]) } };
					toast.success('Configuration saved');
					await applyAction(result);
					return true;
				} else {
					if (actionData?.fields) {
						scraperErrors = { ...scraperErrors, [id]: actionData.fields };
						toast.error('Please fix the errors in the form before saving.');
					} else {
						toast.error(actionData?.error || 'Failed to save');
					}
					return false;
				}
			} else {
				toast.error('Failed to save');
				return false;
			}
		} catch {
			toast.error('Network error');
			return false;
		} finally {
			scraperSaving = { ...scraperSaving, [id]: false };
		}
	}

	async function toggleEnabled(id: string) {
		if (scraperSaving[id]) return;

		const previousState = scraperValues[id]?.enabled === true;

		scraperValues = {
			...scraperValues,
			[id]: { ...$state.snapshot(scraperValues[id]), enabled: !previousState }
		};

		console.log('toggleEnabled saving:', $state.snapshot(scraperValues[id]));
		const success = await saveScraperConfig(id);

		if (!success) {
			// Rollback optimistic update on failure
			scraperValues = {
				...scraperValues,
				[id]: { ...scraperValues[id], enabled: previousState }
			};
		}
	}

	async function deleteScript(id: string) {
		try {
			const data = new FormData();
			data.append('id', id);

			const res = await fetch('?/delete', {
				method: 'POST',
				body: data
			});
			const text = await res.text();
			const result = deserialize(text);

			if (result.type === 'success') {
				const actionData = result.data as { success?: boolean; error?: string } | undefined;
				if (actionData?.success) {
					deletedScripts.push(id);
					toast.success('Script deleted');
					await applyAction(result); // Invalidate and update state without reload
				} else {
					toast.error(actionData?.error || 'Failed to delete script');
				}
			} else {
				toast.error('Failed to delete script');
			}
		} catch {
			toast.error('Network error');
		}
	}
</script>

<section class="flex-1 flex flex-col min-h-0">
	<!-- Fixed header -->
	<div class="shrink-0 border-b px-4 py-4 md:px-8 md:py-5">
		<div class="mx-auto max-w-7xl flex items-center justify-between">
			<div>
				<h1 class="text-2xl font-bold">Scripts Engine</h1>
				<p class="text-sm text-muted-foreground mt-0.5">
					Custom scrapers powered by the Goja engine
				</p>
			</div>
			<div class="flex items-center gap-2">
				<Button variant="outline" href="/scripts/docs">Documentation</Button>
				<Button href="/scripts/new">
					<Plus class="mr-2 h-4 w-4" /> Add Script
				</Button>
			</div>
		</div>
	</div>

	<!-- Scrollable cards area -->
	<div class="flex-1 overflow-y-auto min-h-0">
		<div class="mx-auto max-w-7xl p-4 md:p-8 pb-16">
			<div class="columns-1 md:columns-2 gap-6">
				{#each visibleScripts as script (script.id)}
					{@const meta = data.meta.find((m) => m.id === script.id)}
					<ScriptCard
						{script}
						{meta}
						scraperValues={scraperValues[script.id] || {}}
						scraperErrors={scraperErrors[script.id] || {}}
						isConfirmedEnabled={scraperBaseline[script.id]?.enabled === true}
						tainted={!scraperTainted[script.id] || (scraperSaving[script.id] ?? false)}
						saving={scraperSaving[script.id] ?? false}
						onToggleEnabled={() => toggleEnabled(script.id)}
						onSaveConfig={() => saveScraperConfig(script.id)}
						onDelete={() => deleteScript(script.id)}
						onValuesChange={(v) => (scraperValues = { ...scraperValues, [script.id]: v })}
					/>
				{/each}

				{#if visibleScripts.length === 0}
					<div class="col-span-full">
						<Empty.Root class="border py-16">
							<Empty.Media variant="icon">
								<FileCode />
							</Empty.Media>
							<Empty.Header>
								<Empty.Title>No scripts yet</Empty.Title>
								<Empty.Description>
									Add a script to create a custom scraper, or restart your backend to seed the
									defaults.
								</Empty.Description>
							</Empty.Header>
							<Empty.Content>
								<Button href="/scripts/new">
									<Plus class="mr-2 h-4 w-4" /> Add Script
								</Button>
							</Empty.Content>
						</Empty.Root>
					</div>
				{/if}
			</div>
		</div>
	</div>
</section>
