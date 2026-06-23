<script lang="ts">
	import { superForm, type SuperValidated } from 'sveltekit-superforms';
	import { zodClient } from 'sveltekit-superforms/adapters';
	import { aiConfigSchema, type AiConfigData } from '../../../routes/(app)/settings/schema';
	import { Input } from '$lib/components/ui/input';
	import * as Field from '$lib/components/ui/field';
	import * as InputGroup from '$lib/components/ui/input-group';
	import Maximize2 from '@lucide/svelte/icons/maximize-2';
	import { toast } from 'svelte-sonner';
	import PromptEditorDialog from './prompt-editor-dialog.svelte';
	import AiProviderFields from '$lib/components/forms/ai-provider-fields.svelte';
	import Section from './section.svelte';
	import { untrack } from 'svelte';

	interface Props {
		data: SuperValidated<AiConfigData, { type: 'success' | 'error'; text: string }>;
	}
	let { data }: Props = $props();

	const sf = superForm(
		untrack(() => data),
		{
			validators: zodClient(aiConfigSchema),
			dataType: 'json',
			resetForm: false,
			onUpdated({ form }) {
				if (form.message) {
					if (form.message.type === 'success') {
						toast.success(form.message.text);
					} else if (form.message.type === 'error') {
						toast.error(form.message.text);
					}
				}
			}
		}
	);

	const { form, errors, enhance, submitting, tainted, submit } = sf;

	let promptDialogOpen = $state(false);

	// When prompt is saved from dialog, we submit the form programmatically
	function savePrompt() {
		submit();
		promptDialogOpen = false;
	}

	const isTainted = (t: Record<string, unknown> | undefined) =>
		t !== undefined && Object.keys(t).length > 0;
</script>

<form method="POST" action="?/saveAi" use:enhance autocomplete="off">
	<Section
		title="AI"
		description="Configure the AI provider used to analyze and rank job listings."
		tainted={isTainted($tainted)}
		submitting={$submitting}
		onreset={() => sf.reset()}
	>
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
			errors={{ apikey: $errors.ai_api_key?.[0], model: $errors.ai_model?.[0] }}
		/>

		<Field.Set>
			<Field.Group>
				<Field.Field>
					<Field.Label for="ai_prompt">Custom prompt</Field.Label>

					<InputGroup.Root class="resize-y overflow-auto min-h-28 max-h-94 flex flex-col">
						<InputGroup.Textarea
							placeholder="leave blank to use the default prompt"
							id="ai_prompt"
							bind:value={$form.ai_prompt}
						/>
						<InputGroup.Addon align="block-end">
							<InputGroup.Button
								type="button"
								class="ml-auto"
								onclick={() => (promptDialogOpen = true)}
								aria-label="Open prompt editor"
							>
								<Maximize2 />
							</InputGroup.Button>
						</InputGroup.Addon>
					</InputGroup.Root>

					<PromptEditorDialog
						bind:open={promptDialogOpen}
						bind:value={$form.ai_prompt}
						saving={$submitting}
						onsave={savePrompt}
					/>

					{#if $errors.ai_prompt}
						<Field.Error>{$errors.ai_prompt}</Field.Error>
					{/if}
				</Field.Field>

				<Field.Field>
					<Field.Label for="ai_rate_limit_rpm">Requests per minute</Field.Label>
					<Input
						type="number"
						min="0"
						id="ai_rate_limit_rpm"
						name="ai_rate_limit_rpm"
						bind:value={$form.ai_rate_limit_rpm}
						placeholder="0 — unlimited"
					/>
					<Field.Description>
						Caps how many AI requests the scraper sends per minute. Useful for providers with strict
						rate limits (e.g. Groq free tier: 30 RPM). Set to 0 to use default.
					</Field.Description>
					{#if $errors.ai_rate_limit_rpm}
						<Field.Error>{$errors.ai_rate_limit_rpm}</Field.Error>
					{/if}
				</Field.Field>

				<Field.Field>
					<Field.Label for="ai_request_timeout_s">Request timeout</Field.Label>
					<Input
						type="number"
						min="0"
						id="ai_request_timeout_s"
						bind:value={$form.ai_request_timeout_s}
						placeholder="0 — default timeout"
					/>
					<Field.Description>
						Maximum time in seconds to wait for an AI response. Set to 0 to use default.
					</Field.Description>
					{#if $errors.ai_request_timeout_s}
						<Field.Error>{$errors.ai_request_timeout_s}</Field.Error>
					{/if}
				</Field.Field>
			</Field.Group>
		</Field.Set>
	</Section>
</form>
