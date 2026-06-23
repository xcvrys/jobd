<script lang="ts">
	import { slide } from 'svelte/transition';
	import { Eye, EyeOff, ChevronDown } from '@lucide/svelte';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import * as Field from '$lib/components/ui/field';
	import * as InputGroup from '$lib/components/ui/input-group';
	import type { ScraperMeta } from '$lib/types';

	let {
		meta,
		values,
		onchange,
		errors = {},
		label,
		accordionStyle = false,
		hideHeader = false
	}: {
		meta: ScraperMeta;
		values: Record<string, unknown>;
		onchange: (v: Record<string, unknown>) => void;
		errors?: Record<string, string>;
		label?: string;
		accordionStyle?: boolean;
		hideHeader?: boolean;
	} = $props();

	// Local state so controlled inputs don't reset cursor position on each keystroke.
	// svelte-ignore state_referenced_locally
	let local = $state<Record<string, unknown>>({ ...values });
	let showPassword = $state<Record<string, boolean>>({});
	let showFields = $derived(hideHeader);

	// Sync enabled from parent so external enable/disable controls stay in sync.
	$effect(() => {
		local.enabled = values.enabled;
	});

	function update(key: string, val: unknown) {
		local[key] = val;
		onchange($state.snapshot(local));
	}
</script>

<div class="flex flex-col">
	{#if accordionStyle}
		{#if !hideHeader}
			<button
				type="button"
				class="flex w-full items-center gap-2 text-left py-0.5"
				onclick={() => (showFields = !showFields)}
			>
				<span class="flex-1 text-sm font-medium">{label ?? meta.name}</span>
				<ChevronDown
					class="h-4 w-4 shrink-0 text-muted-foreground transition-transform duration-200 {showFields
						? 'rotate-180'
						: ''}"
				/>
			</button>
		{/if}

		{#if showFields}
			<div
				class="flex flex-col gap-3 {hideHeader ? '' : 'pt-3 mt-2 border-t'}"
				transition:slide={{ duration: 150 }}
			>
				{#each meta.fields.filter((f) => f.key !== 'enabled') as field (field.key)}
					{#if field.type === 'boolean'}
						<label class="flex items-center gap-2 cursor-pointer select-none">
							<Checkbox
								checked={local[field.key] === true}
								aria-invalid={errors[field.key] ? true : undefined}
								onCheckedChange={(v) => update(field.key, v === true)}
							/>
							<span class="text-sm">{field.label}{field.required ? ' *' : ''}</span>
						</label>
					{:else}
						<Field.Group class="gap-1">
							<Field.Label for={`${meta.id}-${field.key}`} class="w-full">
								{field.label}{field.required ? ' *' : ''}
							</Field.Label>
							<InputGroup.Root>
								<InputGroup.Input
									id={`${meta.id}-${field.key}`}
									type={field.type === 'number' ? 'number' : 'text'}
									style={field.type === 'password' && !showPassword[field.key]
										? '-webkit-text-security: disc'
										: undefined}
									autocomplete="off"
									min={field.min}
									max={field.max}
									minlength={field.min_len}
									maxlength={field.max_len}
									value={local[field.key] != null ? String(local[field.key]) : ''}
									aria-invalid={errors[field.key] ? true : undefined}
									oninput={(e) =>
										update(
											field.key,
											field.type === 'number'
												? e.currentTarget.value === ''
													? undefined
													: Number(e.currentTarget.value)
												: e.currentTarget.value
										)}
								/>
								{#if field.type === 'password'}
									<InputGroup.Addon align="inline-end">
										<InputGroup.Button
											tabindex={-1}
											onclick={() => (showPassword[field.key] = !showPassword[field.key])}
											aria-label={showPassword[field.key] ? 'Hide password' : 'Show password'}
										>
											{#if showPassword[field.key]}
												<EyeOff />
											{:else}
												<Eye />
											{/if}
										</InputGroup.Button>
									</InputGroup.Addon>
								{/if}
							</InputGroup.Root>
							{#if field.description}
								<Field.Description>{field.description}</Field.Description>
							{/if}
							{#if errors[field.key]}
								<Field.Error>{errors[field.key]}</Field.Error>
							{/if}
						</Field.Group>
					{/if}
				{/each}
			</div>
		{/if}
	{:else}
		<label class="flex items-center gap-3 cursor-pointer select-none">
			<Checkbox
				checked={local.enabled === true}
				onCheckedChange={(v) => update('enabled', v === true)}
			/>
			<div>
				<span class="text-sm font-medium">{label ?? meta.name}</span>
				{#if !label && meta.description}
					<p class="text-xs text-muted-foreground">{meta.description}</p>
				{/if}
			</div>
		</label>

		{#if local.enabled === true}
			<div class="flex flex-col gap-3 pl-7 mt-0" transition:slide={{ duration: 150 }}>
				{#each meta.fields.filter((f) => f.key !== 'enabled') as field (field.key)}
					{#if field.type === 'boolean'}
						<label class="flex items-center gap-2 cursor-pointer select-none">
							<Checkbox
								checked={local[field.key] === true}
								aria-invalid={errors[field.key] ? true : undefined}
								onCheckedChange={(v) => update(field.key, v === true)}
							/>
							<span class="text-sm">{field.label}{field.required ? ' *' : ''}</span>
						</label>
					{:else}
						<Field.Group class="gap-1">
							<Field.Label for={`${meta.id}-${field.key}`} class="w-full">
								{field.label}{field.required ? ' *' : ''}
							</Field.Label>
							<InputGroup.Root>
								<InputGroup.Input
									id={`${meta.id}-${field.key}`}
									type={field.type === 'number' ? 'number' : 'text'}
									style={field.type === 'password' && !showPassword[field.key]
										? '-webkit-text-security: disc'
										: undefined}
									autocomplete="off"
									min={field.min}
									max={field.max}
									minlength={field.min_len}
									maxlength={field.max_len}
									value={local[field.key] != null ? String(local[field.key]) : ''}
									aria-invalid={errors[field.key] ? true : undefined}
									oninput={(e) =>
										update(
											field.key,
											field.type === 'number'
												? e.currentTarget.value === ''
													? undefined
													: Number(e.currentTarget.value)
												: e.currentTarget.value
										)}
								/>
								{#if field.type === 'password'}
									<InputGroup.Addon align="inline-end">
										<InputGroup.Button
											tabindex={-1}
											onclick={() => (showPassword[field.key] = !showPassword[field.key])}
											aria-label={showPassword[field.key] ? 'Hide password' : 'Show password'}
										>
											{#if showPassword[field.key]}
												<EyeOff />
											{:else}
												<Eye />
											{/if}
										</InputGroup.Button>
									</InputGroup.Addon>
								{/if}
							</InputGroup.Root>
							{#if field.description}
								<Field.Description>{field.description}</Field.Description>
							{/if}
							{#if errors[field.key]}
								<Field.Error>{errors[field.key]}</Field.Error>
							{/if}
						</Field.Group>
					{/if}
				{/each}
			</div>
		{/if}
	{/if}
</div>
