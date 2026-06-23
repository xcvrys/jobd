import type { PageServerLoad, Actions } from './$types';
import { superValidate, message, fail } from 'sveltekit-superforms';
import { zod } from 'sveltekit-superforms/adapters';
import { setupSchema } from './schema';
import type { ScraperMeta } from '$lib/types';
import { redirect } from '@sveltejs/kit';

export type SetupMessage = {
	type: 'error' | 'api_error' | 'success';
	error?: string;
	fields?: Record<string, unknown>;
	rawFields?: Record<string, unknown>;
};

export const load: PageServerLoad = async ({ fetch }) => {
	const res = await fetch('/api/v1/scrapers/meta');
	const scrapers: ScraperMeta[] = await res.json();

	const form = await superValidate(zod(setupSchema));

	// Initialize scraper settings in the form data
	form.data.scrapers = Object.fromEntries(scrapers.map((s) => [s.id, { ...s.values }]));

	return { scrapers, form };
};

export const actions: Actions = {
	default: async ({ request, fetch }) => {
		const form = await superValidate(request, zod(setupSchema));

		if (!form.valid) {
			return fail(400, { form });
		}

		const res = await fetch('/api/v1/setup', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(form.data)
		});

		if (res.ok) {
			throw redirect(303, '/');
		}

		const err = await res.json().catch(() => ({}));
		return message(
			form,
			{
				type: 'api_error',
				error: err?.error ?? 'Something went wrong. Please try again.',
				fields: err?.fields ?? {},
				rawFields: err?.fields ?? {}
			},
			{
				status: (res.status >= 400 && res.status <= 599
					? res.status
					: 400) as import('@sveltejs/kit').NumericRange<400, 599>
			}
		);
	}
};
