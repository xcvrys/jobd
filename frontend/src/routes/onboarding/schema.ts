import { z } from 'zod/v3';

export const scheduleConfigSchema = z.object({
	cron: z.string().min(1, 'Required'),
	jitter_minutes: z.number().int().min(0).default(0)
});

export type ScheduleConfig = z.infer<typeof scheduleConfigSchema>;

export const setupSchema = z
	.object({
		ai_enabled: z.boolean().default(false),
		ai_provider: z.enum(['openrouter', 'anthropic', 'groq', 'ollama']),
		ai_api_key: z.string().default(''),
		ai_model: z.string().default(''),
		ai_prompt: z.string().default(''),
		scrapers: z.record(z.string(), z.record(z.string(), z.unknown())),
		keywords: z
			.array(z.string().min(1))
			.min(1, 'At least one keyword is required')
			.max(5, 'Max 5 keywords'),
		banned_keywords: z.array(z.string()).default([]),
		banned_companies: z.array(z.string()).default([]),
		schedule: scheduleConfigSchema
	})
	.superRefine((data, ctx) => {
		const hasEnabledScraper = Object.values(data.scrapers).some(
			(v) => typeof v === 'object' && v !== null && 'enabled' in v && v.enabled === true
		);
		if (!hasEnabledScraper) {
			ctx.addIssue({
				code: z.ZodIssueCode.custom,
				message: 'At least one scraper must be enabled',
				path: ['scrapers']
			});
		}
	});

export type SetupSchema = typeof setupSchema;
export type SetupData = z.infer<typeof setupSchema>;
