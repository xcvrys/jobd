<script lang="ts">
	import * as Card from '$lib/components/ui/card';
	import { Button } from '$lib/components/ui/button';
	import { Badge } from '$lib/components/ui/badge';
	import { Code, Save } from '@lucide/svelte';
	import ScraperCard from '$lib/components/settings/scraper-card.svelte';
	import DeleteScriptDialog from './delete-script-dialog.svelte';
	import type { DynamicScraper, ScraperMeta } from '$lib/types';

	let {
		script,
		meta,
		scraperValues,
		scraperErrors,
		isConfirmedEnabled,
		tainted,
		saving,
		onToggleEnabled,
		onSaveConfig,
		onDelete,
		onValuesChange
	}: {
		script: DynamicScraper;
		meta?: ScraperMeta;
		scraperValues: Record<string, unknown>;
		scraperErrors: Record<string, string>;
		isConfirmedEnabled: boolean;
		tainted: boolean;
		saving: boolean;
		onToggleEnabled: () => void;
		onSaveConfig: () => void;
		onDelete: () => void;
		onValuesChange: (v: Record<string, unknown>) => void;
	} = $props();

	const hasConfig = $derived(meta && meta.fields.filter((f) => f.key !== 'enabled').length > 0);
	const isEnabled = $derived(scraperValues?.enabled === true);
</script>

<div
	class="relative flex flex-col break-inside-avoid mb-6 group p-[1px] overflow-hidden bg-border"
>
	{#if isConfirmedEnabled}
		<div
			class="absolute inset-[-150%] z-0 animate-[spin_4s_linear_infinite] bg-[conic-gradient(from_90deg_at_50%_50%,transparent_0%,transparent_85%,var(--color-primary)_100%)]"
		></div>
	{/if}

	<Card.Root
		class="flex flex-col flex-1 relative z-10 h-full w-full border-none rounded-none"
	>
		<Card.Header class="pb-3 border-b">
			<div class="flex flex-wrap items-start justify-between gap-4">
				<div class="flex-1 min-w-[240px]">
					<div class="flex items-center gap-2 flex-wrap">
						<Card.Title class="truncate {isEnabled ? 'text-primary' : ''} transition-colors"
							>{script.name}</Card.Title
						>
						{#if meta}
							<Badge
								variant={isEnabled ? 'default' : 'outline'}
								class="rounded-none transition-colors duration-300"
							>
								{isEnabled ? 'Enabled' : 'Disabled'}
							</Badge>
						{/if}
					</div>
					{#if script.description}
						<Card.Description class="mt-1">{script.description}</Card.Description>
					{/if}
				</div>
				<div class="flex flex-wrap items-center gap-2 shrink-0">
					{#if meta}
						<Button variant="outline" size="sm" onclick={onToggleEnabled} class="rounded-none">
							{isEnabled ? 'Disable' : 'Enable'}
						</Button>
					{/if}
					<Button variant="outline" size="sm" href={`/scripts/${script.id}`} class="rounded-none">
						<Code class="h-4 w-4 mr-1.5" /> Edit
					</Button>
					<DeleteScriptDialog ondelete={onDelete} />
				</div>
			</div>
		</Card.Header>
		{#if hasConfig}
			<Card.Content class="flex-1">
				<ScraperCard
					meta={meta as ScraperMeta}
					accordionStyle
					hideHeader
					values={scraperValues}
					onchange={onValuesChange}
					errors={scraperErrors}
				/>
			</Card.Content>
			<Card.Footer class="border-t justify-end">
				<Button
					type="button"
					size="sm"
					variant={tainted ? 'outline' : 'default'}
					disabled={tainted || saving}
					onclick={onSaveConfig}
					class="rounded-none"
				>
					<Save class="mr-2 h-4 w-4" /> Save Configuration
				</Button>
			</Card.Footer>
		{:else}
			<Card.Content class="pt-4 pb-4">
				<p class="text-sm text-muted-foreground italic">No configuration fields defined.</p>
			</Card.Content>
		{/if}
	</Card.Root>
</div>
