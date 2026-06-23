<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import * as Field from '$lib/components/ui/field';
	import TagList from './tag-list.svelte';

	let {
		items,
		onadd,
		onremove,
		placeholder = 'Add item',
		maxItems,
		hints,
		hintToggle = false,
		error
	}: {
		items: string[];
		onadd: (val: string) => void;
		onremove: (val: string) => void;
		placeholder?: string;
		maxItems?: number;
		hints?: string[];
		hintToggle?: boolean;
		error?: string;
	} = $props();

	let inputValue = $state('');

	const atMax = $derived(maxItems !== undefined && items.length >= maxItems);

	function submit() {
		const val = inputValue.trim();
		if (!val || items.includes(val) || atMax) return;
		onadd(val);
		inputValue = '';
	}

	function clickHint(hint: string) {
		if (hintToggle && items.includes(hint)) {
			onremove(hint);
		} else if (!atMax) {
			onadd(hint);
		}
	}
</script>

<Field.Group class="gap-2">
	<TagList {items} {onremove} class="min-h-7" />
	<Field.Field>
		<div class="flex gap-2">
			<Input
				bind:value={inputValue}
				{placeholder}
				disabled={atMax}
				onkeydown={(e) => {
					if (e.key === 'Enter') {
						e.preventDefault();
						submit();
					}
				}}
			/>
			<Button
				type="button"
				variant="outline"
				disabled={atMax || !inputValue.trim()}
				onclick={submit}>Add</Button
			>
		</div>
		{#if hints?.length}
			<div class="flex flex-wrap gap-1.5">
				{#each hints as hint (hint)}
					{#if !items.includes(hint) || hintToggle}
						<Button
							variant={hintToggle && items.includes(hint) ? 'default' : 'outline'}
							type="button"
							onclick={() => clickHint(hint)}
							disabled={!hintToggle && atMax}
						>
							{hint}
						</Button>
					{/if}
				{/each}
			</div>
		{/if}
		{#if error}
			<Field.Error>{error}</Field.Error>
		{/if}
	</Field.Field>
</Field.Group>
