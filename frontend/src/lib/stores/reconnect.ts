import { toast } from 'svelte-sonner';

const activeSources = new Set<EventSource>();

let isUnloading = false;
if (typeof window !== 'undefined') {
	const handleUnload = () => {
		isUnloading = true;
		for (const source of activeSources) {
			source.close();
		}
		activeSources.clear();
	};
	window.addEventListener('beforeunload', handleUnload);
	window.addEventListener('pagehide', handleUnload);
}

export function createReconnectingEventSource(
	url: string,
	listeners: Record<string, (event: MessageEvent) => void>,
	options?: { maxAttempts?: number; baseDelay?: number; heartbeatTimeout?: number }
): { close: () => void } {
	const maxAttempts = options?.maxAttempts ?? 5;
	const baseDelay = options?.baseDelay ?? 1500;
	// How long to wait without a message before assuming the server is dead
	const heartbeatTimeoutLimit = options?.heartbeatTimeout ?? 20000;

	let source: EventSource | null = null;
	let attempt = 0;
	let retryTimeout: ReturnType<typeof setTimeout> | null = null;
	let heartbeatTimer: ReturnType<typeof setTimeout> | null = null;

	// Resets the countdown timer every time we hear from the server
	function resetHeartbeat() {
		if (heartbeatTimer) clearTimeout(heartbeatTimer);
		heartbeatTimer = setTimeout(() => {
			console.warn('SSE Heartbeat missed. Forcing reconnect...');
			forceReconnect();
		}, heartbeatTimeoutLimit);
	}

	function forceReconnect() {
		if (isUnloading) return;
		// Manually trigger the error handling logic
		source?.close();
		handleDisconnect();
	}

	function handleDisconnect() {
		if (isUnloading) return;

		if (heartbeatTimer) clearTimeout(heartbeatTimer);
		if (source) {
			activeSources.delete(source);
			source.close();
		}
		source = null;
		attempt++;

		if (attempt === 1) {
			toast.error('Connection lost. Reconnecting…', { id: 'sse' });
		} else if (attempt === maxAttempts) {
			toast.error('Last reconnect attempt…', { id: 'sse' });
		}

		if (attempt > maxAttempts) {
			toast.error('Could not reconnect. Please refresh.', { id: 'sse' });
			return;
		}

		// Exponential backoff
		const delay = baseDelay * Math.pow(2, attempt - 1);
		retryTimeout = setTimeout(connect, delay);
	}

	function connect() {
		source = new EventSource(url);
		activeSources.add(source);

		source.addEventListener('open', () => {
			if (attempt > 0) {
				toast.dismiss('sse');
				toast.success('Reconnected!', { id: 'sse', duration: 2000 });
			}
			attempt = 0;
			resetHeartbeat(); // Start the timer when connected
		});

		// 1. Wrap custom listeners so they reset the heartbeat
		for (const [event, handler] of Object.entries(listeners)) {
			source.addEventListener(event, (e) => {
				resetHeartbeat();
				handler(e as MessageEvent);
			});
		}

		// 2. Listen to generic messages in case the server just sends raw data
		source.addEventListener('message', resetHeartbeat);

		// 3. Reset heartbeat on server pings
		source.addEventListener('ping', resetHeartbeat);

		// 4. Handle actual browser-detected errors (if proxy isn't masking them)
		source.addEventListener('error', (error) => {
			if (isUnloading) return;
			console.error('SSE Browser Event Error:', error);
			handleDisconnect();
		});
	}

	connect();

	return {
		close() {
			toast.dismiss('sse');
			if (retryTimeout) clearTimeout(retryTimeout);
			if (heartbeatTimer) clearTimeout(heartbeatTimer);
			if (source) {
				activeSources.delete(source);
				source.close();
			}
			source = null;
		}
	};
}
