export type Status = 'new' | 'to_apply' | 'applied' | 'interviewing' | 'rejected' | 'dismissed';

export type Job = {
	hash: string;
	scrape_id: number;
	title: string;
	company: string;
	url: string;
	source: string;
	ai_score: number | null;
	ai_summary: string | null;
	description: string;
	status: Status;
	discovered_at: string;
	updated_at: string;
};

export type Scrape = {
	id: number;
	trigger_id: string;
	scraper_id: string;
	started_at: string;
	finished_at: string | null;
	jobs_found: number;
	jobs_new: number;
	status: 'running' | 'done' | 'error' | 'cancelled';
	error: string | null;
};

export type LogEvent = {
	time: string;
	status: 'ok' | 'warn' | 'error' | 'info';
	message: string;
	job_hash?: string;
};

export type ScraperFieldType = 'text' | 'number' | 'boolean' | 'password';

export type ScraperField = {
	key: string;
	label: string;
	description?: string;
	type: ScraperFieldType;
	required: boolean;
	min?: number;
	max?: number;
	min_len?: number;
	max_len?: number;
};

export type ScraperMeta = {
	id: string;
	name: string;
	description?: string;
	fields: ScraperField[];
	values: Record<string, unknown>;
};

export type DynamicScraper = {
	id: string;
	name: string;
	description: string;
	engine: 'goja' | 'nodejs';
	script: string;
	fields_json: string;
	created_at?: string;
	updated_at?: string;
};
