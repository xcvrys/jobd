import { deserialize } from '$app/forms';
import type { ActionResult } from '@sveltejs/kit';
import { toast } from 'svelte-sonner';
import type { Job, Status } from './columns';
import { page } from '$app/state';
import { SvelteURLSearchParams } from 'svelte/reactivity';
import type { VisibilityState } from '@tanstack/table-core';

export class JobsState {
	jobs = $state<Job[]>([]);
	offset = $state(0);
	hasMore = $state(false);
	loadingMore = $state(false);
	reanalyzingMissing = $state(false);
	selectedJob = $state<Job | null>(null);
	columnVisibility = $state<VisibilityState>({});

	private PAGE_SIZE = 20;
	private STORAGE_KEY = 'jobs-column-visibility';

	constructor(initialJobs: Job[], initialVisibility: VisibilityState) {
		this.jobs = [...initialJobs];
		this.hasMore = initialJobs.length >= this.PAGE_SIZE;
		this.offset = this.hasMore ? this.PAGE_SIZE : initialJobs.length;
		this.columnVisibility = initialVisibility;
	}

	updateJobs(newJobs: Job[]) {
		this.jobs = [...newJobs];
		this.hasMore = newJobs.length >= this.PAGE_SIZE;
		this.offset = this.hasMore ? this.PAGE_SIZE : newJobs.length;
	}

	toggleColumn = (id: string) => {
		this.columnVisibility = {
			...this.columnVisibility,
			[id]: !(this.columnVisibility[id] ?? true)
		};
		document.cookie = `${this.STORAGE_KEY}=${JSON.stringify(this.columnVisibility)}; path=/; max-age=31536000`;
	};

	onStatusChange = async (hash: string, newStatus: Status) => {
		const job = this.jobs.find((j) => j.hash === hash);
		if (!job || job.status === newStatus) return;
		const prevStatus = job.status;
		
		job.status = newStatus;
		if (this.selectedJob?.hash === hash) {
			this.selectedJob.status = newStatus;
		}
		try {
			const data = new FormData();
			data.append('hash', hash);
			data.append('status', newStatus);
			const response = await fetch('?/updateStatus', { method: 'POST', body: data });
			const result = deserialize(await response.text()) as ActionResult;
			if (result.type === 'error' || result.type === 'failure') {
				throw new Error();
			}
		} catch {
			job.status = prevStatus;
			if (this.selectedJob?.hash === hash) {
				this.selectedJob.status = prevStatus;
			}
			toast.error('Failed to update status');
		}
	};

	onDelete = async (hash: string) => {
		const deleted = this.jobs.find((j) => j.hash === hash);
		this.jobs = this.jobs.filter((j) => j.hash !== hash);
		try {
			const data = new FormData();
			data.append('hash', hash);
			const response = await fetch('?/delete', { method: 'POST', body: data });
			const result = deserialize(await response.text()) as ActionResult;
			if (result.type === 'error' || result.type === 'failure') {
				throw new Error();
			}
		} catch {
			if (deleted) this.jobs = [...this.jobs, deleted];
			toast.error('Failed to delete job');
		}
	};

	onReanalyze = async (hash: string) => {
		try {
			const data = new FormData();
			data.append('hash', hash);
			const response = await fetch('?/reanalyze', { method: 'POST', body: data });
			const result = deserialize(await response.text()) as ActionResult;
			if (result.type === 'success' && result.data) {
				const { warning } = result.data as { warning?: string };
				if (warning === 'job is already in the analysis queue') {
					toast.info('Already queued for analysis');
				} else {
					toast.success('Job queued for reanalysis');
					if (warning)
						toast.warning('AI is currently disabled — job will be processed when re-enabled');
				}
			} else {
				throw new Error();
			}
		} catch {
			toast.error('Failed to queue reanalysis');
		}
	};

	onReanalyzeMissing = async () => {
		this.reanalyzingMissing = true;
		try {
			const response = await fetch('?/reanalyzeMissing', { method: 'POST', body: new FormData() });
			const result = deserialize(await response.text()) as ActionResult;
			if (result.type === 'success' && result.data) {
				const { enqueued, warning } = result.data as { enqueued: number; warning?: string };
				toast.success(
					enqueued === 0
						? 'No jobs missing analysis'
						: `Queued ${enqueued} job${enqueued === 1 ? '' : 's'} for analysis`
				);
				if (warning)
					toast.warning('AI is currently disabled — jobs will be processed when re-enabled');
			} else {
				throw new Error();
			}
		} catch {
			toast.error('Failed to queue reanalysis');
		} finally {
			this.reanalyzingMissing = false;
		}
	};

	loadMore = async () => {
		if (this.loadingMore || !this.hasMore) return;
		this.loadingMore = true;
		try {
			const params = new SvelteURLSearchParams(page.url.search);
			params.set('limit', String(this.PAGE_SIZE));
			params.set('offset', String(this.offset));

			const data = new FormData();
			for (const [key, value] of params.entries()) {
				data.append(key, value);
			}

			const response = await fetch('?/loadMore', { method: 'POST', body: data });
			const result = deserialize(await response.text()) as ActionResult;
			if (result.type === 'success' && result.data) {
				const more = result.data.jobs as Job[];
				this.jobs = [...this.jobs, ...more];
				this.offset += more.length;
				this.hasMore = more.length === this.PAGE_SIZE;
			}
		} finally {
			this.loadingMore = false;
		}
	};
}
