import type { PageServerLoad, Actions } from './$types';
import type { DynamicScraper, ScraperMeta } from '$lib/types';

export const load: PageServerLoad = async ({ fetch }) => {
	const [dynamicRes, metaRes] = await Promise.all([
		fetch('/api/v1/dynamic-scrapers'),
		fetch('/api/v1/scrapers/meta')
	]);

	const scripts: DynamicScraper[] = await dynamicRes.json().catch(() => []);
	const meta: ScraperMeta[] = await metaRes.json().catch(() => []);

	return {
		scripts,
		meta
	};
};

export const actions: Actions = {
	delete: async ({ request, fetch }) => {
		const data = await request.formData();
		const id = data.get('id')?.toString();
		if (!id) return { success: false, error: 'Missing ID' };

		const res = await fetch(`/api/v1/dynamic-scrapers/${id}`, { method: 'DELETE' });
		if (!res.ok) {
			return { success: false, error: 'Failed to delete script' };
		}
		return { success: true };
	},
	saveConfig: async ({ request, fetch }) => {
		const data = await request.formData();
		const id = data.get('id')?.toString();
		const configStr = data.get('config')?.toString();
		console.log('Svelte saveConfig action received config:', configStr);
		if (!id || !configStr) return { success: false, error: 'Missing data' };

		const res = await fetch(`/api/v1/scrapers/${id}/config`, {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: configStr
		});

		if (res.ok) return { success: true };
		if (res.status === 409) return { success: false, error: 'Cannot save while a scan is running' };
		const err = await res.json().catch(() => ({}));
		return { success: false, error: err.error || 'Failed to save', fields: err.fields };
	}
};
