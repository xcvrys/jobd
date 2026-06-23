import type { PageServerLoad } from './$types';
import type { Job, ScraperMeta } from '$lib/types';
import { fetchScrapes, fetchScrapeJobs } from '$lib/api';

export const load: PageServerLoad = async ({ fetch }) => {
	const [scrapesResult, metaRes] = await Promise.all([
		fetchScrapes(fetch, 50, 0),
		fetch('/api/v1/scrapers/meta')
	]);
	const scrapers: ScraperMeta[] = metaRes.ok ? await metaRes.json() : [];
	const scraperNames = Object.fromEntries(scrapers.map((s) => [s.id, s.name]));

	const scrapes = scrapesResult.data;
	const jobsByScrape: Record<number, Job[]> = {};

	const jobsPromises = scrapes.map(async (scrape) => {
		if (scrape.jobs_found > 0) {
			const jobs = await fetchScrapeJobs(fetch, scrape.id);
			jobsByScrape[scrape.id] = jobs;
		} else {
			jobsByScrape[scrape.id] = [];
		}
	});

	await Promise.all(jobsPromises);

	return { scrapes, scraperNames, jobsByScrape };
};
