import { z } from 'zod/v3';
import { scheduleConfigSchema } from '../../onboarding/schema';

export { scheduleConfigSchema };

export const aiConfigBase = z.object({
	ai_provider: z.enum(['anthropic', 'openrouter', 'groq', 'ollama']),
	ai_api_key: z.string().default(''),
	ai_model: z.string().default(''),
	ai_prompt: z.string().default(''),
	ai_rate_limit_rpm: z.coerce.number().int().min(0).default(0),
	ai_request_timeout_s: z.coerce.number().int().min(0).default(120)
});

export const aiConfigSchema = aiConfigBase.superRefine((data, ctx) => {
	if (data.ai_provider !== 'ollama' && !data.ai_api_key) {
		ctx.addIssue({
			code: z.ZodIssueCode.custom,
			message: 'API key is required',
			path: ['ai_api_key']
		});
	}
});

export const scrapingConfigSchema = z.object({
	keywords: z
		.array(z.string().min(1))
		.min(1, 'At least one keyword is required')
		.max(5, 'Max 5 keywords'),
	banned_keywords: z.array(z.string()).default([]),
	banned_companies: z.array(z.string()).default([])
});

// Mirrors AppConfig in backend/internal/config/config.go — update this when the struct changes.
export const configSchema = z
	.object({
		...aiConfigBase.shape,
		...scrapingConfigSchema.shape,
		schedule: scheduleConfigSchema
	})
	.superRefine((data, ctx) => {
		if (data.ai_provider !== 'ollama' && !data.ai_api_key) {
			ctx.addIssue({
				code: z.ZodIssueCode.custom,
				message: 'API key is required',
				path: ['ai_api_key']
			});
		}
	});

export type AiConfigData = z.infer<typeof aiConfigSchema>;
export type ScrapingConfigData = z.infer<typeof scrapingConfigSchema>;

export type ConfigSchema = typeof configSchema;
export type ConfigData = z.infer<typeof configSchema>;
