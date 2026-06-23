<script lang="ts">
	import { RadioGroup } from 'bits-ui';
	import { Input } from '$lib/components/ui/input';
	import * as InputGroup from '$lib/components/ui/input-group';
	import * as Field from '$lib/components/ui/field';
	import { buttonVariants } from '$lib/components/ui/button';
	import { cn } from '$lib/utils';
	import { PROVIDERS, PROVIDER_HINT_MODELS } from '$lib/constants';
	import Eye from '@lucide/svelte/icons/eye';
	import EyeOff from '@lucide/svelte/icons/eye-off';

	type Provider = (typeof PROVIDERS)[number];

	let {
		provider,
		onproviderchange,
		apikey,
		onapikeychange,
		model,
		onmodelchange,
		errors = {}
	}: {
		provider: Provider;
		onproviderchange: (p: Provider) => void;
		apikey: string;
		onapikeychange: (k: string) => void;
		model: string;
		onmodelchange: (m: string) => void;
		errors?: { apikey?: string; model?: string };
	} = $props();

	let showKey = $state(false);

	function selectProvider(prov: Provider) {
		if (provider === prov) return;
		onproviderchange(prov);
		onmodelchange('');
	}
</script>

<Field.Set>
	<Field.Legend>Provider</Field.Legend>
	<RadioGroup.Root value={provider} class="flex flex-wrap gap-2">
		{#each PROVIDERS as prov (prov)}
			<RadioGroup.Item
				value={prov}
				onclick={() => selectProvider(prov)}
				class={cn(
					buttonVariants({ variant: provider === prov ? 'default' : 'outline' }),
					'cursor-pointer capitalize'
				)}
			>
				{prov}
			</RadioGroup.Item>
		{/each}
	</RadioGroup.Root>
	{#if provider === 'ollama'}
		<p class="text-[0.8rem] text-muted-foreground mt-2">
			Note: To prevent timeouts from typical local <code class="rounded bg-muted px-1 py-0.5 text-[10px] font-mono">OLLAMA_NUM_PARALLEL: 1</code> limits, the backend is configured to process jobs one by one.
		</p>
	{/if}
</Field.Set>

<Field.Set>
	<Field.Group>
		{#if provider !== 'ollama'}
			<Field.Field>
				<Field.Label for="ai_api_key">API Key</Field.Label>
				<InputGroup.Root>
					<InputGroup.Input
						id="ai_api_key"
						type="text"
						style={showKey ? '' : '-webkit-text-security: disc'}
						value={apikey}
						oninput={(e) => onapikeychange((e.target as HTMLInputElement).value)}
						placeholder="sk-..."
						autocomplete="off"
					/>
					<InputGroup.Addon align="inline-end">
						<InputGroup.Button
							class="bg-transparent!"
							onclick={() => (showKey = !showKey)}
							aria-label={showKey ? 'Hide key' : 'Reveal key'}
						>
							{#if showKey}
								<EyeOff />
							{:else}
								<Eye />
							{/if}
						</InputGroup.Button>
					</InputGroup.Addon>
				</InputGroup.Root>
				{#if errors.apikey}
					<Field.Error>{errors.apikey}</Field.Error>
				{/if}
			</Field.Field>
		{/if}

		<Field.Field>
			<Field.Label for="ai_model">
				Model <span class="font-normal text-muted-foreground">(optional)</span>
			</Field.Label>
			<Input
				id="ai_model"
				value={model}
				oninput={(e) => onmodelchange((e.target as HTMLInputElement).value)}
				placeholder="leave blank to use provider default"
			/>
			{#if PROVIDER_HINT_MODELS[provider]?.length}
				<div class="mt-1 flex flex-wrap gap-1.5">
					{#each PROVIDER_HINT_MODELS[provider] as m (m)}
						<button
							type="button"
							onclick={() => onmodelchange(m)}
							class={cn(
								'cursor-pointer rounded-md border px-2 py-0.5 text-xs transition-colors',
								model === m
									? 'border-primary bg-primary text-primary-foreground'
									: 'border-border text-muted-foreground hover:border-input hover:text-foreground'
							)}
						>
							{m}
						</button>
					{/each}
				</div>
			{/if}
			{#if errors.model}
				<Field.Error>{errors.model}</Field.Error>
			{/if}
		</Field.Field>
	</Field.Group>
</Field.Set>
