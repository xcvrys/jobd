<script lang="ts">
	import { Badge } from '$lib/components/ui/badge';
	import type { BadgeVariant } from '$lib/components/ui/badge/badge.svelte';
	import { Button } from '$lib/components/ui/button';
	import { Separator } from '$lib/components/ui/separator';
	import XIcon from '@lucide/svelte/icons/x';
	import ExternalLinkIcon from '@lucide/svelte/icons/external-link';
	import type { Job, Status } from '$lib/types';
	import { STATUS_BADGE_VARIANTS, ALL_STATUSES } from '$lib/constants';
	import { formatDateTime } from '$lib/utils';
	import { getSettingsStore } from '$lib/stores/settings.svelte.js';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import * as Accordion from '$lib/components/ui/accordion';

	const settings = getSettingsStore();

	let {
		job,
		onclose,
		onStatusChange,
		onDelete,
		onReanalyze
	}: {
		job: Job;
		onclose: () => void;
		onStatusChange?: (hash: string, status: Status) => void;
		onDelete?: (hash: string) => void;
		onReanalyze?: (hash: string) => void;
	} = $props();

	const urlHostname = $derived.by(() => {
		try {
			return new URL(job.url).hostname.replace(/^www\./, '');
		} catch {
			return job.url;
		}
	});

	let accordionValue = $derived<string | undefined>(undefined);

	// FIXME:
	// $effect(() => {
	// 	// Reset state when a new job is selected
	// 	void job.hash;
	// 	accordionValue = undefined;
	// });
</script>

<div
	class="absolute inset-0 z-10 sm:relative sm:inset-auto sm:z-auto w-full h-full border-l flex flex-col overflow-hidden bg-background"
>
	<div class="flex items-center justify-between px-4 h-12 border-b border-border">
		<span class="text-xs font-semibold uppercase tracking-wide text-muted-foreground"
			>Job detail</span
		>
		<Button variant="ghost" size="icon" class="h-6 w-6" onclick={onclose}>
			<XIcon size={14} />
		</Button>
	</div>

	<div class="flex-1 overflow-y-auto p-4 flex flex-col gap-4">
		<div>
			<h2 class="text-base font-semibold leading-tight">{job.title}</h2>
			<p class="text-sm text-muted-foreground mt-0.5">{job.company}</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<Badge variant={STATUS_BADGE_VARIANTS[job.status] as BadgeVariant}>{job.status}</Badge>
			{#if job.ai_score != null}
				<span class="text-xs text-muted-foreground"
					>AI Score: <span class="font-semibold text-foreground">{job.ai_score}</span></span
				>
			{/if}
		</div>

		{#if job.ai_summary}
			<div>
				<p class="text-xs font-semibold uppercase tracking-wide text-muted-foreground mb-1.5">
					AI Summary
				</p>
				<p class="text-sm leading-relaxed whitespace-pre-wrap">{job.ai_summary}</p>
			</div>
		{/if}

		{#if job.description}
			<Accordion.Root
				type="single"
				class="w-full border-0 rounded-none"
				bind:value={accordionValue}
			>
				<Accordion.Item value="description" class="border-b-0">
					<Accordion.Trigger
						class="hover:no-underline text-xs font-semibold uppercase tracking-wide text-muted-foreground hover:text-foreground transition-colors"
					>
						<span class="flex-1 text-left">Description</span>
					</Accordion.Trigger>
					<Accordion.Content class="pt-2 pb-0">
						<p class="text-sm leading-relaxed whitespace-pre-wrap">{job.description}</p>
					</Accordion.Content>
				</Accordion.Item>
			</Accordion.Root>
		{/if}

		<Separator />

		<div class="flex flex-col gap-2.5 text-sm">
			<div class="flex justify-between gap-2">
				<span class="text-muted-foreground shrink-0">Source URL</span>
				<!-- eslint-disable svelte/no-navigation-without-resolve -->
				<a
					href={job.url}
					target="_blank"
					rel="noreferrer"
					class="text-primary underline-offset-2 hover:underline flex items-center gap-1 truncate"
				>
					{urlHostname}
					<ExternalLinkIcon size={12} class="shrink-0" />
				</a>
				<!-- eslint-enable svelte/no-navigation-without-resolve -->
			</div>

			{#if job.source}
				<div class="flex justify-between gap-2">
					<span class="text-muted-foreground shrink-0">Source</span>
					<span class="text-right truncate">{job.source}</span>
				</div>
			{/if}

			<div class="flex justify-between gap-2">
				<span class="text-muted-foreground shrink-0">Hash</span>
				<span class="font-mono text-xs text-right truncate">{job.hash}</span>
			</div>

			<div class="flex justify-between gap-2">
				<span class="text-muted-foreground shrink-0">Discovered</span>
				<span class="text-right">{formatDateTime(job.discovered_at, settings.use24h)}</span>
			</div>

			<div class="flex justify-between gap-2">
				<span class="text-muted-foreground shrink-0">Updated</span>
				<span class="text-right">{formatDateTime(job.updated_at, settings.use24h)}</span>
			</div>
		</div>
	</div>

	<div class="p-4 border-t border-border flex gap-2 justify-end bg-muted/10 shrink-0">
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="outline" size="sm">Update Status</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="end">
				<DropdownMenu.RadioGroup
					value={job.status}
					onValueChange={(v) => onStatusChange?.(job.hash, v as Status)}
				>
					{#each ALL_STATUSES as s (s.value)}
						<DropdownMenu.RadioItem value={s.value}>{s.label}</DropdownMenu.RadioItem>
					{/each}
				</DropdownMenu.RadioGroup>
			</DropdownMenu.Content>
		</DropdownMenu.Root>

		<Button variant="outline" size="sm" onclick={() => onReanalyze?.(job.hash)}>Re-analyze</Button>
		<Button
			variant="destructive"
			size="sm"
			onclick={() => {
				onDelete?.(job.hash);
				onclose();
			}}
		>
			Delete
		</Button>
	</div>
</div>
