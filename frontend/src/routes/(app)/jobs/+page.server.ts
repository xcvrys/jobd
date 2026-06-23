import type { Job } from '$lib/types';
import type { PageServerLoad, Actions } from './$types';
import { fail } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ fetch, url, cookies }) => {
	const params = new URLSearchParams(url.searchParams);
	const selectedHash = params.get('selected');
	params.set('limit', '20');
	params.delete('offset');
	params.delete('selected');
	const jobsRes = await fetch(`/api/v1/jobs?${params}`);
	const jobs: Job[] = jobsRes.ok ? await jobsRes.json() : [];

	if (selectedHash) {
		// If it's not in the top 20, the client will fetch it directly and show a loading spinner.
	}

	const cookieStr = cookies.get('jobs-column-visibility');
	let columnVisibility = {};
	if (cookieStr) {
		try {
			columnVisibility = JSON.parse(cookieStr);
		} catch {
			/* empty */
		}
	}

	return { jobs, columnVisibility, selectedHash };
};

export const actions: Actions = {
	loadMore: async ({ request, fetch }) => {
		const data = await request.formData();
		const params = new URLSearchParams();
		for (const [key, value] of data.entries()) {
			params.set(key, value.toString());
		}
		const res = await fetch(`/api/v1/jobs?${params}`);
		if (!res.ok) return fail(res.status, { error: 'Failed to load more jobs' });
		const jobs: Job[] = await res.json();
		return { jobs };
	},

	updateStatus: async ({ request, fetch }) => {
		const data = await request.formData();
		const hash = data.get('hash')?.toString();
		const status = data.get('status')?.toString();
		if (!hash || !status) return fail(400, { error: 'Missing hash or status' });

		const res = await fetch(`/api/v1/jobs/${hash}/status`, {
			method: 'PATCH',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ status })
		});
		if (!res.ok) return fail(res.status, { error: 'Failed to update status' });
		return { success: true };
	},

	delete: async ({ request, fetch }) => {
		const data = await request.formData();
		const hash = data.get('hash')?.toString();
		if (!hash) return fail(400, { error: 'Missing hash' });

		const res = await fetch(`/api/v1/jobs/${hash}`, { method: 'DELETE' });
		if (!res.ok) return fail(res.status, { error: 'Failed to delete job' });
		return { success: true };
	},

	reanalyze: async ({ request, fetch }) => {
		const data = await request.formData();
		const hash = data.get('hash')?.toString();
		if (!hash) return fail(400, { error: 'Missing hash' });

		const res = await fetch(`/api/v1/jobs/${hash}/reanalyze`, { method: 'POST' });
		if (!res.ok) return fail(res.status, { error: 'Failed to reanalyze job' });
		const result = await res.json();
		return { success: true, warning: result.warning };
	},

	reanalyzeMissing: async ({ fetch }) => {
		const res = await fetch('/api/v1/ai/reanalyze-missing', { method: 'POST' });
		if (!res.ok) return fail(res.status, { error: 'Failed to reanalyze missing' });
		const result = await res.json();
		return { success: true, enqueued: result.enqueued, warning: result.warning };
	}
};
