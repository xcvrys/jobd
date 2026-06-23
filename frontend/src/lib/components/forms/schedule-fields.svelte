<script
	lang="ts"
	generics="T extends { schedule: { cron: string; jitter_minutes: number } }, E extends { schedule?: { cron?: string[]; jitter_minutes?: string[] } }"
>
	import { Button } from '$lib/components/ui/button';
	import * as Field from '$lib/components/ui/field';
	import * as InputGroup from '$lib/components/ui/input-group';
	import type { Writable, Readable } from 'svelte/store';

	interface Props {
		form: Writable<T>;
		errors: Readable<E>;
	}

	let { form, errors }: Props = $props();

	const PRESETS = [
		{ label: 'Daily 6am', value: '0 6 * * *' },
		{ label: 'Weekdays 8am', value: '0 8 * * 1-5' },
		{ label: 'Every 16h', value: '@every 16h' }
	];
</script>

<Field.Set>
	<Field.Field>
		<Field.Label for="s_cron">Cron expression</Field.Label>
		<InputGroup.Root>
			<InputGroup.Input
				id="s_cron"
				type="text"
				bind:value={$form.schedule.cron}
				placeholder="0 */6 * * *"
				class="font-mono"
			/>
		</InputGroup.Root>
		{#if $errors.schedule?.cron}
			<Field.Error>{$errors.schedule.cron}</Field.Error>
		{/if}
		<div class="flex flex-wrap gap-1.5">
			{#each PRESETS as preset (preset.value)}
				<Button
					type="button"
					variant="outline"
					onclick={() => ($form.schedule.cron = preset.value)}
				>
					{preset.label}
				</Button>
			{/each}
		</div>
	</Field.Field>
</Field.Set>

<Field.Separator />

<Field.Set>
	<Field.Field>
		<Field.Label for="s_jitter_minutes">
			Jitter <span class="font-normal text-muted-foreground">(optional)</span>
		</Field.Label>
		<InputGroup.Root>
			<InputGroup.Input
				id="s_jitter_minutes"
				type="number"
				min={0}
				bind:value={$form.schedule.jitter_minutes}
				placeholder="0"
			/>
			<InputGroup.Addon align="inline-end">
				<InputGroup.Text>minutes</InputGroup.Text>
			</InputGroup.Addon>
		</InputGroup.Root>
	</Field.Field>
	{#if ($form.schedule.jitter_minutes ?? 0) === 0}
		<p class="text-xs text-accent-4">
			No jitter means requests fire at exact intervals — some sites detect the pattern and may block
			the scraper. Consider adding at least a few minutes.
		</p>
	{/if}
</Field.Set>
