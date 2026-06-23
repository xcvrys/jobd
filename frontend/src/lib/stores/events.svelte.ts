import { getContext, setContext } from 'svelte';
import { createReconnectingEventSource } from './reconnect.js';
import { SvelteDate } from 'svelte/reactivity';

export type ScanStatus = 'idle' | 'running' | 'error';
export type LogFilter = 'all' | 'info' | 'ok' | 'warn' | 'error';

export type LogEntry = {
	job_hash?: string;
	time: string;
	status: string;
	message: string;
};

export type JobUpdate = {
	hash: string;
	ai_score: number;
	ai_summary: string;
};

type RawLog = { time: string; status: string; message: string; job_hash?: string };

const EVENT_STORE_KEY = Symbol('event-store');

export class EventStore {
	// Performance Note: We manually maintain separate state arrays instead of using $derived().
	// This ensures that appending a new log via SSE is an O(1) push operation.
	// If we used $derived(), every new log would trigger an O(N) array filter, causing UI lag.
	// :)
	logs = $state<LogEntry[]>([]);
	infoLogs = $state<LogEntry[]>([]);
	okLogs = $state<LogEntry[]>([]);
	warnLogs = $state<LogEntry[]>([]);
	errorLogs = $state<LogEntry[]>([]);
	status = $state<ScanStatus>('idle');
	counts = $state({ total: 0, info: 0, ok: 0, warnings: 0, errors: 0 });
	nextScan = $state<Date | null>(null);
	jobUpdates = $state<JobUpdate[]>([]);
	aiQueueStatus = $state({ pending: 0, errors: 0, missing: 0, active: 0 });

	private sse: { close: () => void } | null = null;

	pushLog(raw: RawLog): LogEntry {
		const entry: LogEntry = {
			job_hash: raw.job_hash,
			time: raw.time,
			status: raw.status,
			message: raw.message
		};
		this.logs.push(entry);
		this.counts.total++;
		switch (raw.status) {
			case 'info':
				this.infoLogs.push(entry);
				this.counts.info++;
				break;
			case 'ok':
				this.okLogs.push(entry);
				this.counts.ok++;
				break;
			case 'warn':
				this.warnLogs.push(entry);
				this.counts.warnings++;
				break;
			case 'error':
				this.errorLogs.push(entry);
				this.counts.errors++;
				break;
		}
		return entry;
	}

	unshiftLogs(entries: LogEntry[]) {
		this.logs.unshift(...entries);
		this.counts.total += entries.length;

		const info = [];
		const ok = [];
		const warn = [];
		const err = [];

		for (const e of entries) {
			if (e.status === 'info') info.push(e);
			else if (e.status === 'ok') ok.push(e);
			else if (e.status === 'warn') warn.push(e);
			else if (e.status === 'error') err.push(e);
		}

		if (info.length) {
			this.infoLogs.unshift(...info);
			this.counts.info += info.length;
		}
		if (ok.length) {
			this.okLogs.unshift(...ok);
			this.counts.ok += ok.length;
		}
		if (warn.length) {
			this.warnLogs.unshift(...warn);
			this.counts.warnings += warn.length;
		}
		if (err.length) {
			this.errorLogs.unshift(...err);
			this.counts.errors += err.length;
		}
	}

	clearLogs() {
		this.logs = [];
		this.infoLogs = [];
		this.okLogs = [];
		this.warnLogs = [];
		this.errorLogs = [];
		this.counts = { total: 0, info: 0, ok: 0, warnings: 0, errors: 0 };
	}

	connect() {
		if (this.sse) return;
		this.sse = createReconnectingEventSource(
			'/api/v1/events',
			{
				log_replay: (e) => {
					const entries = JSON.parse((e as MessageEvent).data) as RawLog[];
					for (const raw of entries) this.pushLog(raw);
				},
				log: (e) => this.pushLog(JSON.parse((e as MessageEvent).data) as RawLog),
				state: (e) => {
					this.status = (JSON.parse((e as MessageEvent).data) as { state: ScanStatus }).state;
				},
				next_scan: (e) => {
					this.nextScan = new SvelteDate(
						(JSON.parse((e as MessageEvent).data) as { at: string }).at
					);
				},
				job_update: (e) => {
					this.jobUpdates.push(JSON.parse((e as MessageEvent).data) as JobUpdate);
				},
				ai_queue_status: (e) => {
					this.aiQueueStatus = JSON.parse((e as MessageEvent).data);
				}
			},
			{ heartbeatTimeout: 50000 }
		);
	}

	disconnect() {
		this.sse?.close();
		this.sse = null;
	}
}

export function setEventStore(store: EventStore) {
	setContext(EVENT_STORE_KEY, store);
}

export function getEventStore(): EventStore {
	return getContext<EventStore>(EVENT_STORE_KEY);
}
