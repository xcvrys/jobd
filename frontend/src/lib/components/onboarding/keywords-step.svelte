<script lang="ts">
	import { getContext } from 'svelte';
	import type { SuperForm } from 'sveltekit-superforms';
	import type { SetupData } from '../../../routes/onboarding/schema';
	import * as Field from '$lib/components/ui/field';
	import StepHeader from './step-header.svelte';
	import TagInput from '$lib/components/forms/tag-input.svelte';
	import { KEYWORD_HINTS } from '$lib/constants';

	const sf = getContext<SuperForm<SetupData>>('onboarding_sf');
	const { form, errors } = sf;
</script>

<StepHeader title="Keywords" description="Jobs matching any keyword will be surfaced. Minimum 1.">
	{#snippet titleExtra()}
		<span class="text-base font-normal text-muted-foreground">({$form.keywords.length}/5)</span>
	{/snippet}
</StepHeader>

<div class="flex flex-col gap-3 px-6 pb-6">
	<Field.Set>
		<TagInput
			items={$form.keywords}
			onadd={(val) => ($form.keywords = [...$form.keywords, val])}
			onremove={(val) => ($form.keywords = $form.keywords.filter((k) => k !== val))}
			placeholder="Add keyword"
			maxItems={5}
			hints={KEYWORD_HINTS}
			hintToggle={true}
			error={($errors.keywords as { _errors?: string[] } | undefined)?._errors?.[0]}
		/>
	</Field.Set>
</div>
