<script lang="ts">
	import { goto } from '$app/navigation';
	import { untrack } from 'svelte';
	import { Button } from '$lib/components/ui/button';
	import { toast } from 'svelte-sonner';
	import { javascriptLanguage } from '@codemirror/lang-javascript';
	import { syntaxTree } from '@codemirror/language';
	import { linter, lintGutter, type Diagnostic } from '@codemirror/lint';
	import type { CompletionContext } from '@codemirror/autocomplete';
	import { Save, ArrowLeft } from '@lucide/svelte';
	import ScriptSettingsPanel from '$lib/components/scripts/script-settings-panel.svelte';
	import ScriptCodeEditor from '$lib/components/scripts/script-code-editor.svelte';
	import type { PageData } from './$types';
	import { resolve } from '$app/paths';

	const jsLinter = linter((view) => {
		let diagnostics: Diagnostic[] = [];
		syntaxTree(view.state)
			.cursor()
			.iterate((node) => {
				if (node.type.isError) {
					diagnostics.push({
						from: node.from,
						to: node.to,
						severity: 'error',
						message: 'Syntax error'
					});
				}
			});
		return diagnostics;
	});

	const gojaCompletions = javascriptLanguage.data.of({
		autocomplete: (context: CompletionContext) => {
			let word = context.matchBefore(/\w*/);
			if (!word || (word.from === word.to && !context.explicit)) return null;
			return {
				from: word.from,
				options: [
					{ label: 'log', type: 'function', info: 'log(level, msg string) - Log a message' },
					{ label: 'sleep', type: 'function', info: 'sleep(ms int) - Sleep for ms milliseconds' },
					{
						label: 'httpGet',
						type: 'function',
						info: 'httpGet(url string) (string, error) - HTTP GET request'
					},
					{
						label: 'saveJob',
						type: 'function',
						info: 'saveJob(job map) error - Save a scraped job object'
					},
					{
						label: 'config',
						type: 'variable',
						info: 'Scraper configuration object containing the values defined in schema'
					},
					{ label: 'global', type: 'variable', info: 'Global storage map for the scraper' }
				]
			};
		}
	});

	const nodejsCompletions = javascriptLanguage.data.of({
		autocomplete: (context: CompletionContext) => {
			let word = context.matchBefore(/\w*/);
			if (!word || (word.from === word.to && !context.explicit)) return null;
			return {
				from: word.from,
				options: [
					{
						label: 'require',
						type: 'function',
						info: "require('module') - Require a Node.js module"
					},
					{ label: 'puppeteer', type: 'variable', info: 'Puppeteer library (if required)' },
					{ label: 'saveJob', type: 'function', info: 'saveJob(job) - Save a scraped job object' },
					{ label: 'log', type: 'function', info: 'log(level, msg) - Log a message' },
					{
						label: 'config',
						type: 'variable',
						info: 'Scraper configuration object containing the values defined in schema'
					},
					{ label: 'global', type: 'variable', info: 'Global storage map for the scraper' }
				]
			};
		}
	});

	let { data }: { data: PageData } = $props();

	let script = $state(untrack(() => ({ ...data.script })));
	let originalScript = untrack(() => ({ ...data.script }));
	let isNew = untrack(() => data.isNew);
	let saving = $state(false);
	let idError = $state('');

	let editorExtensions = $derived(
		script.engine === 'nodejs'
			? [nodejsCompletions, jsLinter, lintGutter()]
			: [gojaCompletions, jsLinter, lintGutter()]
	);
	const editorStyles = {
		'.cm-scroller': { fontFamily: 'monospace', fontSize: '13px' }
	};

	function handleKeydown(event: KeyboardEvent) {
		if ((event.ctrlKey || event.metaKey) && event.key === 's') {
			event.preventDefault();
			if (!saving) {
				saveScript();
			}
		}
	}

	async function saveScript() {
		idError = '';

		if (!script.id) {
			idError = 'ID is required';
			return;
		}

		saving = true;
		try {
			const method = isNew ? 'POST' : 'PUT';
			const url = isNew ? `/api/v1/dynamic-scrapers` : `/api/v1/dynamic-scrapers/${script.id}`;

			let payload: Record<string, unknown> = { ...script };
			if (!isNew) {
				payload = {};
				for (const key in script) {
					const k = key as keyof typeof script;
					if (script[k] !== originalScript[k]) {
						payload[k] = script[k];
					}
				}
				if (Object.keys(payload).length === 0) {
					toast.info('No changes to save');
					saving = false;
					return;
				}
			}

			const res = await fetch(url, {
				method,
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});

			if (res.ok) {
				toast.success('Script saved successfully');
				if (isNew) {
					goto(resolve(`/scripts`));
				} else {
					originalScript = { ...script };
				}
			} else {
				const err = await res.json().catch(() => ({}));
				if (res.status === 409) {
					idError = 'A script with this ID already exists';
				} else {
					toast.error(err?.error ?? 'Failed to save script');
				}
			}
		} catch {
			toast.error('Network error');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="flex flex-col flex-1 min-h-0 bg-background">
	<!-- Header -->
	<header class="flex items-center justify-between border-b px-4 py-3 shrink-0">
		<div class="flex items-center gap-4">
			<Button variant="ghost" size="icon" href="/scripts" aria-label="Back to Scripts">
				<ArrowLeft class="h-4 w-4" />
			</Button>
			<div>
				<h1 class="text-lg font-bold leading-tight">
					{isNew ? 'New Script' : script.name || script.id}
				</h1>
				<p class="text-xs text-muted-foreground">
					Modify the scraping engine logic and schema definitions.
				</p>
			</div>
		</div>
		<Button onclick={saveScript} disabled={saving}>
			<Save class="mr-2 h-4 w-4" />
			{saving ? 'Saving...' : 'Save Changes'}
		</Button>
	</header>

	<!-- Editor Workspace -->
	<div
		class="flex-1 w-full min-h-0 grid grid-cols-1 lg:grid-cols-3 divide-y lg:divide-y-0 lg:divide-x border-b"
	>
		<ScriptSettingsPanel bind:script {isNew} {idError} />
		<ScriptCodeEditor
			bind:scriptContent={script.script}
			engine={script.engine}
			extensions={editorExtensions}
			styles={editorStyles}
		/>
	</div>
</div>

<style>
	:global(.codemirror-wrapper > div) {
		height: 100%;
	}
	:global(.codemirror-wrapper .cm-editor) {
		height: 100%;
	}
</style>
