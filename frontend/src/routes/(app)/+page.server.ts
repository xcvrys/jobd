import { fail, type Actions } from '@sveltejs/kit';

export const actions: Actions = {
	toggleScan: async ({ request, fetch }) => {
		const data = await request.formData();
		const intent = data.get('intent');

		const res = await fetch(intent === 'stop' ? '/api/v1/scan/stop' : '/api/v1/scan/trigger', {
			method: 'POST'
		});

		if (res.status === 409) {
			return fail(409, {
				error: intent === 'stop' ? 'No scan is running' : 'Scan is already running'
			});
		} else if (!res.ok) {
			return fail(res.status, { error: 'Failed to toggle scan' });
		}

		return { success: true };
	}
};
