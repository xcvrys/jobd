<script lang="ts">
	import { setContext, untrack } from 'svelte';
	import type { Component } from 'svelte';
	import type { PageData } from './$types';
	import type { SetupMessage } from './+page.server';
	import { superForm } from 'sveltekit-superforms';
	import { zodClient } from 'sveltekit-superforms/adapters';
	import { Button } from '$lib/components/ui/button';
	import { cn } from '$lib/utils';
	import { setupSchema } from './schema';
	import AiStep from '$lib/components/onboarding/ai-step.svelte';
	import ScheduleStep from '$lib/components/onboarding/schedule-step.svelte';
	import ScrapersStep from '$lib/components/onboarding/portals-step.svelte';
	import KeywordsStep from '$lib/components/onboarding/keywords-step.svelte';
	import FiltersStep from '$lib/components/onboarding/filters-step.svelte';
	import { toast } from 'svelte-sonner';

	let { data }: { data: PageData } = $props();

	let submitError = $state<string | null>(null);
	let submitFieldErrors = $state<Record<string, string>>({});
	let scraperErrors = $state<Record<string, Record<string, string>>>({});

	const FIELD_STEP: Record<string, number> = {
		scrapers: 0,
		'schedule.cron': 1,
		'schedule.jitter_minutes': 1,
		ai_provider: 2,
		ai_api_key: 2,
		ai_model: 2,
		keywords: 3,
		banned_keywords: 3,
		banned_companies: 4
	};

	// svelte-ignore state_referenced_locally
	const sf = superForm(data.form, {
		validators: zodClient(setupSchema),
		dataType: 'json',
		resetForm: false,
		onSubmit({ cancel }) {
			if (step < STEPS.length - 1) {
				cancel();
				goNext();
			}
		},
		onError({ result }) {
			submitError = result.error.message || 'An unexpected server error occurred.';
		},
		onUpdated({ form }) {
			if (form.message) {
				const msg = form.message as SetupMessage;
				if (msg.type === 'error' || msg.type === 'api_error') {
					submitError = msg.error ?? 'An unknown error occurred';
					const rawFields: Record<string, unknown> = msg.rawFields ?? {};
					const hasNestedErrors = Object.values(rawFields).some(
						(v) => typeof v === 'object' && v !== null
					);
					if (hasNestedErrors) {
						submitError = 'Scraper configuration is invalid. Please review your scraper settings.';
						submitFieldErrors = { scrapers: 'Check scraper fields' };
						const flattened: Record<string, Record<string, string>> = {};
						for (const [scraperId, errorsObj] of Object.entries(rawFields)) {
							flattened[scraperId] = {};
							const flatten = (obj: Record<string, unknown>, prefix = '') => {
								for (const [k, v] of Object.entries(obj)) {
									if (typeof v === 'object' && v !== null && !Array.isArray(v)) {
										flatten(v as Record<string, unknown>, `${prefix}${k}.`);
									} else {
										flattened[scraperId][`${prefix}${k}`] = Array.isArray(v)
											? v.join(', ')
											: String(v);
									}
								}
							};
							if (typeof errorsObj === 'object' && errorsObj !== null) {
								flatten(errorsObj as Record<string, unknown>);
							}
						}
						scraperErrors = flattened;
						navigate(0);
					} else {
						submitFieldErrors = rawFields as Record<string, string>;
						scraperErrors = {};
					}
				}
			} else if (form.valid) {
				toast.success('Onboarding completed');
			}
		}
	});

	setContext('onboarding_sf', sf);
	setContext(
		'onboarding_scrapers',
		untrack(() => data.scrapers)
	);
	setContext('onboarding_scraper_errors', () => scraperErrors);

	const { form, enhance, submitting } = sf;

	const STEPS: { key: string; label: string; component: Component }[] = [
		{ key: 'scrapers', label: 'Scrapers', component: ScrapersStep },
		{ key: 'schedule', label: 'Schedule', component: ScheduleStep },
		{ key: 'ai', label: 'AI', component: AiStep },
		{ key: 'keywords', label: 'Keywords', component: KeywordsStep },
		{ key: 'filters', label: 'Filters', component: FiltersStep }
	];

	let step = $state(0);
	let maxReached = $state(0);

	const stepValid = $derived([
		Object.values($form.scrapers).some((v) => (v as Record<string, unknown>).enabled === true),
		$form.schedule.cron.trim().length > 0,
		true,
		$form.keywords.length >= 1,
		true
	]);

	const progressPct = $derived(((step + 1) / STEPS.length) * 100);

	$effect(() => {
		if (stepValid[step] && step + 1 > maxReached) {
			maxReached = step + 1;
		}
	});

	function navigate(to: number) {
		if (to < 0 || to > maxReached) return;
		step = to;
	}

	function goNext() {
		if (!stepValid[step] && step === maxReached) return;
		if (step >= STEPS.length - 1) return;
		step += 1;
		if (stepValid[step - 1] && step > maxReached) maxReached = step;
	}
</script>

<section class="flex min-h-screen flex-col items-center justify-center gap-6 p-4 sm:p-8">
	<div class="w-full max-w-2xl">
		<h1 class="text-xl font-semibold tracking-tight">Welcome to jobd</h1>
		<p class="mt-1 text-sm text-muted-foreground">
			Before you can start scraping jobs, complete a quick one-time setup. Takes about two minutes.
			Don't worry if you're not sure — every setting can be changed later.
		</p>
	</div>

	<form
		method="POST"
		use:enhance
		class="flex flex-col w-full max-w-2xl border border-border bg-card shadow-sm flex-1 md:max-h-[60dvh]"
	>
		<!-- Mobile -->
		<div class="flex items-center gap-3 border-b border-border px-4 py-3 md:hidden">
			<div class="relative h-px flex-1 overflow-hidden bg-muted">
				<div
					class="absolute inset-y-0 left-0 bg-foreground transition-[width] duration-300 ease-out"
					style="width: {progressPct}%"
				></div>
			</div>
			<span class="tabular-nums text-xs font-semibold text-muted-foreground">
				{step + 1}&thinsp;/&thinsp;{STEPS.length}
			</span>
		</div>

		<div class="flex flex-1 min-h-0 overflow-hidden">
			<!-- Desktop -->
			<aside class="hidden w-40 shrink-0 flex-col border-r border-border py-5 md:flex">
				{#each STEPS as s, i (i)}
					{@const hasStepError = Object.keys(submitFieldErrors).some((f) => FIELD_STEP[f] === i)}
					<button
						type="button"
						onclick={() => navigate(i)}
						class={cn('flex items-center gap-3 px-4 py-2.5 text-left transition-colors', {
							'bg-muted': i === step,
							'cursor-pointer hover:bg-muted/60': i < step || (i <= maxReached && stepValid[step]),
							'cursor-default opacity-40': i > step && !(i <= maxReached && stepValid[step])
						})}
						aria-current={i === step ? 'step' : undefined}
					>
						<span
							class={cn(
								'relative flex h-5 w-5 shrink-0 items-center justify-center border text-xs font-bold',
								{
									'border-foreground bg-foreground text-background': i === step,
									'border-foreground/40 bg-foreground/10 text-foreground': i < step,
									'border-muted-foreground/30 text-muted-foreground/50': i > step
								}
							)}
						>
							{i < step ? '✓' : i + 1}
							{#if hasStepError}
								<span class="absolute -right-1 -top-1 size-2 rounded-full bg-destructive"></span>
							{/if}
						</span>
						<span
							class={cn('text-xs font-medium leading-tight', {
								'text-foreground': i <= step,
								'text-muted-foreground/60': i > step
							})}
						>
							{s.label}
						</span>
					</button>
				{/each}
			</aside>

			<!-- Content -->
			<div class="flex min-w-0 flex-1 flex-col min-h-0 overflow-hidden">
				<div class="relative flex-1 min-h-0">
					{#each STEPS as { component: StepComponent }, i (i)}
						<div
							class={cn(
								'absolute inset-0 overflow-y-auto invisible opacity-0 pointer-events-none',
								{ 'visible opacity-100 pointer-events-auto': step === i }
							)}
							aria-hidden={step !== i}
							inert={step !== i || undefined}
						>
							<StepComponent />
						</div>
					{/each}
				</div>

				<!-- Submit error -->
				{#if submitError}
					<div class="border-t border-destructive/20 bg-destructive/5 px-6 py-3">
						<p class="text-xs font-medium text-destructive capitalize">{submitError}</p>
						{#if Object.keys(submitFieldErrors).length > 0}
							<ul class="mt-2 space-y-1">
								{#each Object.entries(submitFieldErrors) as [field, message] (field)}
									{@const stepIdx = FIELD_STEP[field]}
									<li class="flex items-baseline gap-1.5 text-xs text-destructive/80">
										<span>•</span>
										<span>{message}</span>
										{#if stepIdx !== undefined}
											<button
												type="button"
												class="shrink-0 underline underline-offset-2 hover:no-underline cursor-pointer"
												onclick={() => navigate(stepIdx)}>Go to {STEPS[stepIdx].label}</button
											>
										{/if}
									</li>
								{/each}
							</ul>
						{/if}
					</div>
				{/if}

				<!-- Navigation footer -->
				<div class="flex items-center justify-between border-t border-border px-6 py-4">
					<Button
						class="cursor-pointer"
						type="button"
						variant="outline"
						disabled={step === 0}
						onclick={() => navigate(step - 1)}>Back</Button
					>
					{#if step < STEPS.length - 1}
						<Button
							type="button"
							class="cursor-pointer"
							disabled={!stepValid[step]}
							onclick={goNext}>Next</Button
						>
					{:else}
						<Button type="submit" class="cursor-pointer" disabled={$submitting}>
							{$submitting ? 'Saving…' : 'Start scraping'}
						</Button>
					{/if}
				</div>
			</div>
		</div>
	</form>
</section>
