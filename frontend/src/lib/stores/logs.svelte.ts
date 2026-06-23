import { getContext, setContext } from 'svelte';
import { toast } from 'svelte-sonner';
import type { EventStore, LogEntry } from './events.svelte.js';

export type { LogEntry };

const LOG_STORE_KEY = Symbol('log-store');

export class LogStore {
	offset = $state(80);
	done = $state(false);
	loading = $state(false);

	constructor(private eventStore: EventStore) {}

	async flush(): Promise<void> {
		const res = await fetch('/api/v1/logs', { method: 'DELETE' });
		if (!res.ok) {
			toast.error('Failed to clear logs. Please try again.');
			return;
		}
		this.offset = 80;
		this.done = false;
		this.eventStore.clearLogs();
		toast.success('Logs cleared successfully.');
	}

	async fetchMore(): Promise<void> {
		if (this.loading || this.done) return;
		this.loading = true;
		try {
			const res = await fetch(`/api/v1/logs?offset=${this.offset}&limit=80`);
			if (!res.ok) return;
			const raw: Array<{ time: string; status: string; message: string; job_hash?: string }> = await res.json();

			const entries: LogEntry[] = new Array(raw.length);

			for (let i = 0; i < raw.length; i++) {
				const r = raw[i];
				entries[i] = {
					job_hash: r.job_hash,
					time: r.time,
					status: r.status,
					message: r.message
				};
			}

			this.eventStore.unshiftLogs(entries);
			this.offset += entries.length;
			if (entries.length < 80) this.done = true;
		} finally {
			this.loading = false;
		}
	}
}

export function setLogStore(store: LogStore) {
	setContext(LOG_STORE_KEY, store);
}

export function getLogStore(): LogStore {
	return getContext<LogStore>(LOG_STORE_KEY);
}
