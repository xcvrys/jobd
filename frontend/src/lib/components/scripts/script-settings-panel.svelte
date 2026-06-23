<script lang="ts">
	import { Input } from '$lib/components/ui/input';
	import { Textarea } from '$lib/components/ui/textarea';
	import * as Field from '$lib/components/ui/field';
	import CodeMirror from 'svelte-codemirror-editor';
	import { json, jsonParseLinter } from '@codemirror/lang-json';
	import { linter, lintGutter } from '@codemirror/lint';
	import { shadcnTheme } from '$lib/codemirror-theme';
	import type { DynamicScraper } from '$lib/types';
	import * as Select from '$lib/components/ui/select';

	let {
		script = $bindable(),
		isNew,
		idError
	}: {
		script: DynamicScraper;
		isNew: boolean;
		idError: string;
	} = $props();

	const jsonExtensions = [linter(jsonParseLinter()), lintGutter()];
</script>

<div class="flex flex-col h-full min-w-0 overflow-y-auto bg-muted/20 border-r">
	<div class="flex flex-col gap-6 p-6 h-full">
		<div class="grid gap-2">
			<Field.Label class={idError ? 'text-destructive' : ''}>ID (lowercase, no spaces)</Field.Label>
			<Input
				bind:value={script.id}
				disabled={!isNew}
				class="bg-background {idError ? 'border-destructive' : ''}"
			/>
			{#if idError}
				<p class="text-[0.8rem] font-medium text-destructive">{idError}</p>
			{/if}
		</div>
		<div class="grid gap-2">
			<Field.Label>Name</Field.Label>
			<Input bind:value={script.name} class="bg-background" />
		</div>
		<div class="grid gap-2">
			<Field.Label>Description</Field.Label>
			<Textarea bind:value={script.description} class="bg-background resize-none h-24" />
		</div>
		<div class="grid gap-2">
			<Field.Label>Engine</Field.Label>
			<Select.Root type="single" bind:value={script.engine}>
				<Select.Trigger class="bg-background">
					{script.engine === 'goja'
						? 'Goja (Lightweight API Engine)'
						: 'Node.js (Puppeteer/Playwright)'}
				</Select.Trigger>
				<Select.Content>
					<Select.Item value="goja">Goja (Lightweight API Engine)</Select.Item>
					<Select.Item value="nodejs">Node.js (Puppeteer/Playwright)</Select.Item>
				</Select.Content>
			</Select.Root>
		</div>

		<div class="flex flex-col gap-2 flex-1">
			<Field.Label>Fields Schema (JSON Array)</Field.Label>
			<div
				class="border rounded-md overflow-hidden bg-background flex-1 flex flex-col codemirror-wrapper min-h-32 mb-4 lg:mb-0"
			>
				<CodeMirror
					bind:value={script.fields_json}
					lang={json()}
					theme={shadcnTheme}
					extensions={jsonExtensions}
				/>
			</div>
		</div>
	</div>
</div>
