import { redirect } from '@sveltejs/kit';
import type { Job, Scrape } from './types';

export function createFetch(fetch: typeof globalThis.fetch) {
	return async (url: string, init?: RequestInit): Promise<Response> => {
		const res = await fetch(url, init);

		if (res.status === 503) {
			const data = await res.json().catch(() => null);
			if (data?.error === 'setup_required') throw redirect(307, '/onboarding');
		}

		return res;
	};
}

export async function fetchScrapes(
	fetch: typeof globalThis.fetch,
	limit = 50,
	offset = 0
): Promise<{ data: Scrape[]; total: number }> {
	const res = await fetch(`/api/v1/scrapes?limit=${limit}&offset=${offset}`);
	if (!res.ok) return { data: [], total: 0 };
	return res.json();
}

export async function fetchScrapeJobs(
	fetch: typeof globalThis.fetch,
	scrapeId: number
): Promise<Job[]> {
	const res = await fetch(`/api/v1/scrapes/${scrapeId}/jobs`);
	if (!res.ok) return [];
	return res.json();
}

export async function updateJobStatus(hash: string, status: string): Promise<void> {
	const res = await fetch(`/api/v1/jobs/${hash}/status`, {
		method: 'PATCH',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ status })
	});
	if (!res.ok) throw new Error(`${res.status}`);
}

export async function deleteJob(hash: string): Promise<void> {
	const res = await fetch(`/api/v1/jobs/${hash}`, { method: 'DELETE' });
	if (!res.ok) throw new Error(`${res.status}`);
}

export async function reanalyzeJob(hash: string): Promise<{ warning?: string }> {
	const res = await fetch(`/api/v1/jobs/${hash}/reanalyze`, { method: 'POST' });
	if (!res.ok) throw new Error(`${res.status}`);
	return res.json();
}

export async function reanalyzeMissing(): Promise<{ enqueued: number; warning?: string }> {
	const res = await fetch('/api/v1/ai/reanalyze-missing', { method: 'POST' });
	if (!res.ok) throw new Error(`${res.status}`);
	return res.json();
}
