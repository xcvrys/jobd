<script lang="ts">
	import { browser } from '$app/environment';
	import { getEventStore } from '$lib/stores/events.svelte.js';
	import { createVirtualizer } from '@tanstack/svelte-virtual';
	import { get } from 'svelte/store';
	import { tick } from 'svelte';

	import type { LogFilter, LogEntry } from '$lib/stores/events.svelte.js';
	import { Button } from './ui/button';
	import { getLogStore } from '$lib/stores/logs.svelte.js';
	import { getSettingsStore } from '$lib/stores/settings.svelte.js';
	import * as Empty from './ui/empty';
	import { resolve } from '$app/paths';

	const events = getEventStore();
	const logStore = getLogStore();
	const settings = getSettingsStore();

	let { filter = 'all' }: { filter?: LogFilter } = $props();

	let container = $state<HTMLDivElement | null>(null);
	let scrolledUp = $state(false);

	const liveLogsByFilter: Record<LogFilter, () => LogEntry[]> = {
		info: () => events.infoLogs,
		all: () => events.logs,
		ok: () => events.okLogs,
		warn: () => events.warnLogs,
		error: () => events.errorLogs
	};

	const filteredLogs = $derived(liveLogsByFilter[filter]());

	const virtualizer = createVirtualizer({
		count: 0,
		getScrollElement: () => container,
		estimateSize: () => 40,
		overscan: 10
	});

	function measure(node: HTMLElement) {
		$virtualizer.measureElement(node);
		return {};
	}

	// Reset scroll position when filter changes so the virtualizer isn't stuck
	// beyond the new (smaller) total height
	$effect(() => {
		void filter;
		scrolledUp = false;
		tick().then(() => {
			if (filteredLogs.length > 0) {
				$virtualizer.scrollToIndex(filteredLogs.length - 1, { align: 'end' });
			}
		});
	});

	// Keep virtualizer count in sync with filtered logs
	$effect(() => {
		get(virtualizer).setOptions({ count: filteredLogs.length });
	});

	// Auto-scroll to actual bottom when new logs arrive (instant, not smooth)
	$effect(() => {
		if (filteredLogs.length > 0 && !scrolledUp) {
			tick().then(() => {
				$virtualizer.scrollToIndex(filteredLogs.length - 1, { align: 'end' });
			});
		}
	});

	function handleScroll() {
		if (!container) return;
		const distanceFromBottom =
			container.scrollHeight - container.scrollTop - container.clientHeight;
		scrolledUp = Math.abs(distanceFromBottom) > 10;

		if (container.scrollTop < 200) {
			loadMore();
		}
	}

	// Smooth scroll to actual bottom — don't reset scrolledUp here,
	// let handleScroll detect arrival so the animation isn't interrupted
	function scrollToBottom() {
		if (!container) return;
		container.scrollTo({ top: container.scrollHeight, behavior: 'smooth' });
	}

	async function loadMore() {
		if (!container || logStore.loading || logStore.done) return;
		const prevScrollHeight = container.scrollHeight;
		await logStore.fetchMore();
		await tick();
		if (container) {
			container.scrollTop += container.scrollHeight - prevScrollHeight;
		}
	}

	function getStatusColor(status: string) {
		switch (status) {
			case 'ok':
				return 'text-accent-3';
			case 'warn':
				return 'text-accent-4';
			case 'error':
				return 'text-destructive';
			case 'info':
				return 'text-accent-5';
			default:
				return 'text-accent-5';
		}
	}

	function formatLogTime(iso: string) {
		return new Date(iso).toLocaleTimeString([], {
			hour: '2-digit',
			minute: '2-digit',
			second: '2-digit',
			hour12: !settings.use24h
		});
	}
</script>

<div
	bind:this={container}
	onscroll={handleScroll}
	class="h-full overflow-y-auto font-mono relative"
>
	<div
		class="sticky top-0 z-10 hidden md:flex items-center gap-4 pl-3 pr-3 py-1.5 bg-background/80 backdrop-blur-sm border-b border-border/50"
	>
		<span
			class="w-20 shrink-0 text-xs font-semibold uppercase tracking-wider text-muted-foreground/50"
		>
			Time
		</span>
		<span
			class="w-16 shrink-0 text-xs font-semibold uppercase tracking-wider text-muted-foreground/50"
		>
			Status
		</span>
		<span class="text-xs font-semibold uppercase tracking-wider text-muted-foreground/50">
			Message
		</span>
	</div>

	{#if browser}
		{#if filteredLogs.length > 0}
			<div class="px-3 py-1.5 text-xs text-muted-foreground">Beginning of history</div>
			<div class="relative" style="height: {$virtualizer.getTotalSize()}px;">
				{#each $virtualizer.getVirtualItems() as item (item.key)}
					{@const log = filteredLogs[item.index]}
					{#if log}
						<div
							class="absolute top-0 left-0 flex w-full flex-col md:flex-row items-start gap-1 md:gap-4 px-3 py-2 md:py-0 text-xs border-b border-border/10 md:border-none"
							style="transform: translateY({item.start}px)"
							data-index={item.index}
							use:measure
						>
							<div class="flex items-center gap-3 md:hidden w-full">
								<span class="text-muted-foreground">{formatLogTime(log.time)}</span>
								<span class={getStatusColor(log.status)}>● {log.status}</span>
							</div>

							<span class="hidden md:block w-20 shrink-0 text-muted-foreground py-0.5"
								>{formatLogTime(log.time)}</span
							>
							<span class="hidden md:block w-16 shrink-0 {getStatusColor(log.status)} py-0.5"
								>● {log.status}</span
							>

							{#if log.job_hash && log.message.split("'").length >= 3}
								{@const parts = log.message.split("'")}
								<span class="text-foreground whitespace-pre-wrap break-words py-0.5 w-full">
									{parts[0]}
									<a
										href={resolve(`/job/${log.job_hash}`)}
										class="text-primary hover:underline bg-accent"
									>
										{parts[1]}
									</a>
									{parts.slice(2).join("'")}
								</span>
							{:else}
								<span class="text-foreground whitespace-pre-wrap break-words py-0.5 w-full">
									{log.message}
								</span>
							{/if}
						</div>
					{/if}
				{/each}
			</div>
		{:else}
			<div class="flex h-full items-center justify-center font-sans">
				<Empty.Root>
					<Empty.Title>No logs available</Empty.Title>
					<Empty.Description>There are currently no logs matching the filter.</Empty.Description>
				</Empty.Root>
			</div>
		{/if}

		{#if scrolledUp}
			<Button variant="outline" onclick={scrollToBottom} class="sticky bottom-3 ml-auto mr-3 flex">
				Resume stream
			</Button>
		{/if}
	{/if}
</div>
