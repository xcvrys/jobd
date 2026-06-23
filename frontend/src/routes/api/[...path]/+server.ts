import type { RequestHandler } from './$types';

const backendPort = process.env.BACKEND_PORT || '3000';
const BACKEND_URL = process.env.BACKEND_URL || `http://backend:${backendPort}`;

export const fallback: RequestHandler = async ({ request, url, fetch }) => {
	// Reconstruct the API URL for the Go backend
	// url.pathname starts with /api/...
	const backendUrl = new URL(url.pathname + url.search, BACKEND_URL);

	const headers = new Headers(request.headers);
	// Strip host header so the backend isn't confused, especially in production
	headers.delete('host');

	const init: RequestInit = {
		method: request.method,
		headers
	};

	if (request.method !== 'GET' && request.method !== 'HEAD') {
		init.body = request.body;
		// @ts-expect-error - SvelteKit types for fetch don't fully support Node's duplex streams yet
		init.duplex = 'half';
	}

	let lastError: unknown;
	const maxTries = request.method === 'GET' || request.method === 'HEAD' ? 3 : 1;

	for (let attempt = 0; attempt < maxTries; attempt++) {
		try {
			const response = await fetch(backendUrl, init);

			return new Response(response.body, {
				status: response.status,
				statusText: response.statusText,
				headers: response.headers
			});
		} catch (e) {
			lastError = e;
			if (attempt < maxTries - 1) {
				await new Promise((resolve) => setTimeout(resolve, 200 * (attempt + 1)));
			}
		}
	}

	console.error('Proxy Error:', lastError);
	return new Response(
		JSON.stringify({ error: 'Bad Gateway - Failed to proxy request to backend' }),
		{ status: 502, headers: { 'Content-Type': 'application/json' } }
	);
};
