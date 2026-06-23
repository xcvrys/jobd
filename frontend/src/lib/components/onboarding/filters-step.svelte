<script lang="ts">
	import { getContext } from 'svelte';
	import type { SuperForm } from 'sveltekit-superforms';
	import type { SetupData } from '../../../routes/onboarding/schema';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import * as Field from '$lib/components/ui/field';
	import StepHeader from './step-header.svelte';
	import TagList from '$lib/components/forms/tag-list.svelte';

	const sf = getContext<SuperForm<SetupData>>('onboarding_sf');
	const { form } = sf;

	let bannedKeywordInput = $state('');
	let bannedCompanyInput = $state('');

	function addBannedKeyword() {
		const val = bannedKeywordInput.trim();
		if (!val || $form.banned_keywords.includes(val)) return;
		$form.banned_keywords = [...$form.banned_keywords, val];
		bannedKeywordInput = '';
	}

	function addBannedCompany() {
		const val = bannedCompanyInput.trim();
		if (!val || $form.banned_companies.includes(val)) return;
		$form.banned_companies = [...$form.banned_companies, val];
		bannedCompanyInput = '';
	}
</script>

<StepHeader title="Filters" description="Exclude jobs or companies from results.">
	{#snippet titleExtra()}
		<span class="text-base font-normal text-muted-foreground">optional</span>
	{/snippet}
</StepHeader>
<div class="flex flex-col gap-3 px-6 pb-6">
	<Field.Set>
		<Field.Legend>Banned Keywords</Field.Legend>
		<Field.Group>
			<TagList
				items={$form.banned_keywords}
				onremove={(kw) => ($form.banned_keywords = $form.banned_keywords.filter((t) => t !== kw))}
			/>
			<Field.Field>
				<div class="flex gap-2">
					<Input
						bind:value={bannedKeywordInput}
						placeholder="Add banned keyword"
						onkeydown={(e) => {
							if (e.key === 'Enter') {
								e.preventDefault();
								addBannedKeyword();
							}
						}}
					/>
					<Button
						type="button"
						variant="outline"
						disabled={!bannedKeywordInput.trim()}
						onclick={addBannedKeyword}>Add</Button
					>
				</div>
			</Field.Field>
		</Field.Group>
	</Field.Set>

	<Field.Separator />

	<Field.Set>
		<Field.Legend>Banned Companies</Field.Legend>
		<Field.Group>
			<TagList
				items={$form.banned_companies}
				onremove={(co) => ($form.banned_companies = $form.banned_companies.filter((t) => t !== co))}
			/>
			<Field.Field>
				<div class="flex gap-2">
					<Input
						bind:value={bannedCompanyInput}
						placeholder="Add company name"
						onkeydown={(e) => {
							if (e.key === 'Enter') {
								e.preventDefault();
								addBannedCompany();
							}
						}}
					/>
					<Button
						type="button"
						variant="outline"
						disabled={!bannedCompanyInput.trim()}
						onclick={addBannedCompany}>Add</Button
					>
				</div>
			</Field.Field>
		</Field.Group>
	</Field.Set>
</div>
