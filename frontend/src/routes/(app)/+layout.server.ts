import { redirect, error } from '@sveltejs/kit';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ fetch, cookies }) => {
	let data: { done: boolean };

	try {
		const res = await fetch(`/api/v1/setup/status`);
		data = await res.json();
	} catch {
		error(503, 'Backend unreachable');
	}

	if (!data.done) throw redirect(307, '/onboarding');

	let config = null;
	try {
		const configRes = await fetch('/api/v1/config');
		if (configRes.ok) {
			const configData = await configRes.json();
			config = configData.config;
		}
	} catch {
		// Ignore
	}

	const use24hCookie = cookies.get('use24h');
	const use24h = use24hCookie ? use24hCookie === 'true' : true;

	const sidebarCookie = cookies.get('sidebar_state');
	const sidebarOpen = sidebarCookie ? sidebarCookie === 'true' : true;

	return { config, use24h, sidebarOpen };
};
