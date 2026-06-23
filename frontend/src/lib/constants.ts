export const PROVIDERS = ['openrouter', 'groq', 'anthropic', 'ollama'] as const;

export const PROVIDER_HINT_MODELS: Record<string, string[]> = {
	anthropic: ['claude-opus-4-8', 'claude-sonnet-4-6', 'claude-haiku-4-5-20251001'],
	openrouter: [
		'openai/gpt-oss-20b:free',
		'google/gemini-2.0-flash',
		'meta-llama/llama-3.3-70b-instruct',
		'openai/gpt-4o'
	],
	groq: [
		'llama-3.1-8b-instant',
		'openai/gpt-oss-20b',
		'llama-3.3-70b-versatile',
		'qwen/qwen3.6-27b'
	],
	ollama: ['llama3.2', 'llama3.1', 'gemma3', 'qwen2.5', 'mistral']
};

export const KEYWORD_HINTS = [
	'Frontend',
	'Backend',
	'Fullstack',
	'Web',
	'DevOps',
	'Mobile',
	'Python',
	'TypeScript',
	'React',
	'C#',
	'Java'
];

import type { Status } from './types';

export const ALL_STATUSES: { value: Status; label: string }[] = [
	{ value: 'new', label: 'New' },
	{ value: 'to_apply', label: 'To Apply' },
	{ value: 'applied', label: 'Applied' },
	{ value: 'interviewing', label: 'Interviewing' },
	{ value: 'rejected', label: 'Rejected' },
	{ value: 'dismissed', label: 'Dismissed' }
];

export const STATUS_BADGE_VARIANTS: Record<
	Status,
	'default' | 'secondary' | 'destructive' | 'outline'
> = {
	new: 'default',
	to_apply: 'outline',
	applied: 'outline',
	interviewing: 'outline',
	rejected: 'destructive',
	dismissed: 'destructive'
};
