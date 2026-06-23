<script lang="ts">
	import { superForm, type SuperValidated } from 'sveltekit-superforms';
	import { zodClient } from 'sveltekit-superforms/adapters';
	import {
		scrapingConfigSchema,
		type ScrapingConfigData
	} from '../../../routes/(app)/settings/schema';
	import * as Field from '$lib/components/ui/field';
	import TagInput from '$lib/components/forms/tag-input.svelte';
	import { KEYWORD_HINTS } from '$lib/constants';
	import Section from './section.svelte';
	import { toast } from 'svelte-sonner';
	import { untrack } from 'svelte';

	interface Props {
		data: SuperValidated<ScrapingConfigData, { type: 'success' | 'error'; text: string }>;
	}
	let { data }: Props = $props();

	const sf = superForm(
		untrack(() => data),
		{
			validators: zodClient(scrapingConfigSchema),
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

	const { form, errors, enhance, submitting, tainted } = sf;

	const isTainted = (t: Record<string, unknown> | undefined) =>
		t !== undefined && Object.keys(t).length > 0;
</script>

<form method="POST" action="?/saveScraping" use:enhance autocomplete="off">
	<Section
		title="Scraping"
		description="Keywords to match against job listings."
		tainted={isTainted($tainted)}
		submitting={$submitting}
		onreset={() => sf.reset()}
	>
		<Field.Set>
			<Field.Group>
				<Field.Field>
					<Field.Label for="s_keywords">Keywords</Field.Label>
					<TagInput
						items={$form.keywords}
						onadd={(val) => ($form.keywords = [...$form.keywords, val])}
						onremove={(val) => ($form.keywords = $form.keywords.filter((k) => k !== val))}
						placeholder="Add keyword..."
						hints={KEYWORD_HINTS}
					/>
					<Field.Description>
						Broad search terms to match job titles and descriptions. Examples: 'frontend', 'go',
						'react'. Note that the AI will further filter the jobs based on these keywords.
					</Field.Description>
					{#if $errors.keywords}
						<Field.Error>{$errors.keywords._errors?.join(', ')}</Field.Error>
					{/if}
				</Field.Field>

				<Field.Field>
					<Field.Label for="s_banned_keywords">Banned keywords</Field.Label>
					<TagInput
						items={$form.banned_keywords}
						onadd={(val) => ($form.banned_keywords = [...$form.banned_keywords, val])}
						onremove={(val) =>
							($form.banned_keywords = $form.banned_keywords.filter((k) => k !== val))}
						placeholder="Add banned keyword..."
					/>
					<Field.Description>
						Strict exact-match exclusion. If a job listing contains any of these, it is completely
						skipped and not analyzed by the AI.
					</Field.Description>
					{#if $errors.banned_keywords}
						<Field.Error>{$errors.banned_keywords._errors?.join(', ')}</Field.Error>
					{/if}
				</Field.Field>

				<Field.Field>
					<Field.Label for="s_banned_companies">Banned companies</Field.Label>
					<TagInput
						items={$form.banned_companies}
						onadd={(val) => ($form.banned_companies = [...$form.banned_companies, val])}
						onremove={(val) =>
							($form.banned_companies = $form.banned_companies.filter((k) => k !== val))}
						placeholder="Add banned company..."
					/>
					<Field.Description>Jobs from these companies will be skipped.</Field.Description>
					{#if $errors.banned_companies}
						<Field.Error>{$errors.banned_companies._errors?.join(', ')}</Field.Error>
					{/if}
				</Field.Field>
			</Field.Group>
		</Field.Set>
	</Section>
</form>
