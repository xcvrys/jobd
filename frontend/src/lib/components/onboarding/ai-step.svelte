<script lang="ts">
	import { getContext } from 'svelte';
	import type { SuperForm } from 'sveltekit-superforms';
	import type { SetupData } from '../../../routes/onboarding/schema';
	import StepHeader from './step-header.svelte';
	import AiProviderFields from '$lib/components/forms/ai-provider-fields.svelte';
	import { Switch } from '$lib/components/ui/switch';
	import { Textarea } from '$lib/components/ui/textarea';
	import { Label } from '$lib/components/ui/label';

	const sf = getContext<SuperForm<SetupData>>('onboarding_sf');
	const { form, errors } = sf;
</script>

<StepHeader title="AI" description="Used to analyze and rank job listings." />

<div class="flex flex-col gap-6 px-6 pb-6">
	<div class="flex items-center justify-between space-x-2 rounded-lg border p-4">
		<div class="space-y-0.5">
			<Label for="ai_enable">Enable AI Job Scoring</Label>
			<p class="text-sm text-muted-foreground">
				Allow AI to score and summarize jobs based on your profile.
			</p>
		</div>
		<Switch
			id="ai_enable"
			checked={$form.ai_enabled}
			onCheckedChange={(v) => ($form.ai_enabled = v)}
		/>
	</div>

	{#if $form.ai_enabled}
		<div class="flex flex-col gap-4">
			<AiProviderFields
				provider={$form.ai_provider}
				onproviderchange={(p) => {
					$form.ai_provider = p;
					$form.ai_model = '';
				}}
				apikey={$form.ai_api_key}
				onapikeychange={(k) => ($form.ai_api_key = k)}
				model={$form.ai_model}
				onmodelchange={(m) => ($form.ai_model = m)}
				errors={{ apikey: $errors?.ai_api_key?.[0], model: $errors?.ai_model?.[0] }}
			/>

			{#if $form.ai_enabled && $form.ai_provider !== 'ollama' && !$form.ai_api_key.trim()}
				<p class="text-xs font-medium text-destructive mt-1">
					Note: AI will not be turned on unless an API key is provided.
				</p>
			{/if}

			<div class="space-y-2 mt-2">
				<Label for="ai_prompt">Your Profile / Resume</Label>
				<p class="text-xs text-muted-foreground">
					Paste your resume or describe your ideal job. The AI will use this to score matches.
				</p>
				<Textarea
					id="ai_prompt"
					bind:value={$form.ai_prompt}
					placeholder="I am a senior frontend developer with 5 years of React experience..."
					class="min-h-[120px]"
				/>
			</div>
		</div>
	{/if}
</div>
