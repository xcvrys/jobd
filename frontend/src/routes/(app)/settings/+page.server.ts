import { fail } from '@sveltejs/kit';
import { superValidate, message } from 'sveltekit-superforms';
import { zod } from 'sveltekit-superforms/adapters';
import { z } from 'zod/v3';
import { aiConfigSchema, scrapingConfigSchema, scheduleConfigSchema } from './schema';
import type { PageServerLoad, Actions } from './$types';
import type { NumericRange } from '@sveltejs/kit';

function getErrorStatus(status: number): NumericRange<400, 599> {
	return (status >= 400 && status <= 599 ? status : 500) as NumericRange<400, 599>;
}

export const load: PageServerLoad = async ({ fetch }) => {
	const configRes = await fetch('/api/v1/config');
	const { config } = await configRes.json();

	const aiForm = await superValidate(
		{
			ai_provider: config.ai_provider ?? 'openrouter',
			ai_api_key: config.ai_api_key ?? '',
			ai_model: config.ai_model ?? '',
			ai_prompt: config.ai_prompt ?? '',
			ai_rate_limit_rpm: config.ai_rate_limit_rpm ?? 0,
			ai_request_timeout_s: config.ai_request_timeout_s ?? 120
		},
		zod(aiConfigSchema)
	);

	const scrapingForm = await superValidate(
		{
			keywords: config.keywords ?? [],
			banned_keywords: config.banned_keywords ?? [],
			banned_companies: config.banned_companies ?? []
		},
		zod(scrapingConfigSchema)
	);

	const scheduleForm = await superValidate(
		{ schedule: config.schedule ?? { cron: '0 9 * * 1-5', jitter_minutes: 0 } },
		zod(z.object({ schedule: scheduleConfigSchema }))
	);

	return {
		aiForm,
		scrapingForm,
		scheduleForm
	};
};

export const actions: Actions = {
	saveAi: async ({ request, fetch }) => {
		const form = await superValidate(request, zod(aiConfigSchema));
		if (!form.valid) return fail(400, { form });

		const res = await fetch('/api/v1/config', {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(form.data)
		});

		if (res.status === 409) {
			return message(
				form,
				{ type: 'error', text: 'Cannot save while a scan is running' },
				{ status: 409 }
			);
		}
		if (!res.ok) {
			const err = await res.json().catch(() => ({}));
			return message(
				form,
				{ type: 'error', text: err?.error || 'Failed to save AI settings' },
				{ status: getErrorStatus(res.status) }
			);
		}

		return message(form, { type: 'success', text: 'AI settings saved' });
	},

	saveScraping: async ({ request, fetch }) => {
		const form = await superValidate(request, zod(scrapingConfigSchema));
		if (!form.valid) return fail(400, { form });

		const res = await fetch('/api/v1/config', {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(form.data)
		});

		if (res.status === 409) {
			return message(
				form,
				{ type: 'error', text: 'Cannot save while a scan is running' },
				{ status: 409 }
			);
		}
		if (!res.ok) {
			const err = await res.json().catch(() => ({}));
			return message(
				form,
				{ type: 'error', text: err?.error || 'Failed to save Scraping settings' },
				{ status: getErrorStatus(res.status) }
			);
		}

		return message(form, { type: 'success', text: 'Scraping settings saved' });
	},

	saveSchedule: async ({ request, fetch }) => {
		const form = await superValidate(request, zod(z.object({ schedule: scheduleConfigSchema })));
		if (!form.valid) return fail(400, { form });

		const res = await fetch('/api/v1/config', {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ schedule: form.data.schedule })
		});

		if (res.status === 409) {
			return message(
				form,
				{ type: 'error', text: 'Cannot save while a scan is running' },
				{ status: 409 }
			);
		}
		if (!res.ok) {
			const err = await res.json().catch(() => ({}));
			return message(
				form,
				{ type: 'error', text: err?.error || 'Failed to save Schedule settings' },
				{ status: getErrorStatus(res.status) }
			);
		}

		return message(form, { type: 'success', text: 'Schedule saved' });
	},

	toggleAi: async ({ request, fetch }) => {
		const data = await request.formData();
		const aiEnabled = data.get('ai_enabled') === 'true';

		const res = await fetch('/api/v1/config', {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ ai_enabled: aiEnabled })
		});

		if (!res.ok) {
			const err = await res.json().catch(() => ({}));
			return fail(res.status, { error: err?.error || 'Failed to update AI setting' });
		}

		return { success: true };
	}
};
