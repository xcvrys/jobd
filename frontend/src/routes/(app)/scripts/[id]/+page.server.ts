import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import type { DynamicScraper } from '$lib/types';

export const load: PageServerLoad = async ({ fetch, params }) => {
	const { id } = params;

	if (id === 'new') {
		return {
			script: {
				id: '',
				name: '',
				description: '',
				engine: 'goja',
				script: `// ==========================================
// JOBD DYNAMIC SCRAPER API REFERENCE (GOJA)
// ==========================================
// 
// Injected Functions:
// - log(level, message) : level can be 'info', 'warn', 'error', 'debug'
// - sleep(ms)           : pauses execution for ms milliseconds
// - httpGet(url)        : performs a GET request, returns string body
// - saveJob({title, company, url, description}) : saves a job to the database
//
// Injected Variables:
// - config : an object containing values from your Fields Schema
//            e.g. config.session_cookie
// - global : an object containing global app configurations
//            e.g. global.keywords, global.banned_keywords, global.banned_companies

log("info", "Starting scraper execution...");

try {
    // Example: Read your custom configurations
    // var session = config.session_cookie;
    
    // Example: Fetch data
    // var html = httpGet("https://example.com/jobs");
    
    // Example: Parse and Save Job
    /*
    saveJob({
        title: "Software Engineer",
        company: "Acme Corp",
        url: "https://example.com/job/123",
        description: "Looking for a software engineer to join our team."
    });
    */
    
    log("info", "Finished successfully");
} catch(err) {
    log("error", "Failed: " + err);
}
`,
				fields_json: `[
  {
    "key": "session_cookie",
    "type": "password",
    "label": "Session Cookie",
    "description": "Used to authenticate requests",
    "required": true
  }
]`
			} as DynamicScraper,
			isNew: true
		};
	}

	const res = await fetch(`/api/v1/dynamic-scrapers/${id}`);
	if (!res.ok) {
		if (res.status === 404) error(404, 'Script not found');
		error(500, 'Failed to fetch script');
	}

	const script: DynamicScraper = await res.json();

	return {
		script,
		isNew: false
	};
};
