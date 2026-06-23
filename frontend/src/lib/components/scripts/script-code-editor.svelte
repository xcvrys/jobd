<script lang="ts">
	import CodeMirror, { type ThemeSpec } from 'svelte-codemirror-editor';
	import { javascript } from '@codemirror/lang-javascript';
	import { shadcnTheme } from '$lib/codemirror-theme';

	let {
		scriptContent = $bindable(),
		engine,
		extensions,
		styles
	}: {
		scriptContent: string;
		engine: string;
		extensions: import('@codemirror/state').Extension[];
		styles: ThemeSpec;
	} = $props();
</script>

<div class="lg:col-span-2 flex flex-col h-full min-h-0 min-w-0 bg-background relative group">
	<div
		class="absolute right-4 top-2 z-10 px-2 py-1 bg-muted/80 backdrop-blur text-[10px] font-mono text-muted-foreground uppercase rounded pointer-events-none opacity-50"
	>
		{engine === 'nodejs' ? 'Node.js' : 'Goja (ES6)'}
	</div>
	<div class="flex-1 overflow-hidden h-full codemirror-wrapper">
		<CodeMirror
			bind:value={scriptContent}
			lang={javascript()}
			{extensions}
			theme={shadcnTheme}
			{styles}
		/>
	</div>
</div>
