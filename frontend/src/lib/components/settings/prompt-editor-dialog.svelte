<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';

	let {
		open = $bindable(false),
		value = $bindable(''),
		saving = false,
		onsave
	}: {
		open: boolean;
		value: string;
		saving?: boolean;
		onsave: () => void;
	} = $props();

	let backdropDiv: HTMLDivElement;
	let textareaEl: HTMLTextAreaElement;

	const allowedKeywords: Record<string, string> = {
		keywords: 'text-accent-1 bg-accent-1/10 ring-accent-1/20',
		job_title: 'text-accent-4 bg-accent-4/10 ring-accent-4/20',
		job_company: 'text-accent-1 bg-accent-1/10 ring-accent-1/20',
		job_description: 'text-accent-1 bg-accent-1/10 ring-accent-1/20',
		banned_keywords: 'text-accent-2 bg-accent-2/10 ring-accent-2/20',
		banned_companies: 'text-accent-2 bg-accent-2/10 ring-accent-2/20'
	};

	const fallbackColor = 'text-accent-5 bg-accent-5/10 ring-accent-5/20';

	let highlightedText = $derived.by(() => {
		if (!value) return '';

		const escaped = value.replace(
			/[&<>'"]/g,
			(tag) =>
				({
					'&': '&amp;',
					'<': '&lt;',
					'>': '&gt;',
					"'": '&#39;',
					'"': '&quot;'
				})[tag] || tag
		);

		return escaped.replace(/\{\{(.*?)\}\}/g, (match, innerWord) => {
			const keyword = innerWord.trim();
			const colorClass = allowedKeywords[keyword] || fallbackColor;

			return `<span class="ring-1 ring-inset ${colorClass}">${match}</span>`;
		});
	});

	function handleScroll() {
		if (backdropDiv && textareaEl) {
			backdropDiv.scrollTop = textareaEl.scrollTop;
			backdropDiv.scrollLeft = textareaEl.scrollLeft;
		}
	}

	function insertKeyword(keyword: string) {
		const start = textareaEl.selectionStart;
		const end = textareaEl.selectionEnd;
		const textToInsert = `{{${keyword}}}`;

		value = value.substring(0, start) + textToInsert + value.substring(end);

		setTimeout(() => {
			textareaEl.focus();
			textareaEl.selectionStart = textareaEl.selectionEnd = start + textToInsert.length;
		}, 0);
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="flex h-[70vh] flex-col sm:max-w-2xl">
		<Dialog.Header>
			<Dialog.Title>Custom prompt</Dialog.Title>
			<Dialog.Description>Use custom block to inject scraped job data to prompt</Dialog.Description>
		</Dialog.Header>

		<div class="flex flex-wrap gap-2">
			{#each Object.entries(allowedKeywords) as [keyword, colorClass] (keyword)}
				<Button variant="outline" onclick={() => insertKeyword(keyword)} class={colorClass}>
					{keyword}
				</Button>
			{/each}
		</div>

		<div
			class="relative flex-1 overflow-hidden rounded-[4px] border border-input bg-background text-sm shadow-sm"
		>
			<div
				bind:this={backdropDiv}
				class="pointer-events-none absolute inset-0 overflow-hidden whitespace-pre-wrap break-words p-3 text-foreground"
				aria-hidden="true"
			>
				<!-- eslint-disable-next-line svelte/no-at-html-tags -->
				{@html highlightedText}
			</div>

			<textarea
				bind:this={textareaEl}
				bind:value
				onscroll={handleScroll}
				placeholder="Type your prompt here..."
				class="absolute inset-0 h-full w-full resize-none bg-transparent p-3 text-transparent caret-foreground placeholder:text-muted-foreground focus:outline-none focus-visible:ring-2 focus-visible:ring-ring"
				spellcheck="false"
			></textarea>
		</div>

		<div class="rounded-md bg-muted/50 text-xs text-muted-foreground mb-1">
			<p class="font-medium text-foreground">Automatically appended to prompt:</p>
			<code class="break-all"
				>You must respond ONLY with a valid JSON object matching this schema: &#123;"score": 8.5,
				"summary": "Brief explanation"&#125;.</code
			>
		</div>

		<Dialog.Footer class="shrink-0 flex justify-end gap-2 border-t px-4 py-3">
			<Button variant="outline" onclick={() => (open = false)}>Close</Button>
			<Button onclick={onsave} disabled={saving}>Save</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
