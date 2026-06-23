package db

import (
	"context"
	"fmt"
)

var defaultScrapers = []UpsertDynamicScraperParams{
	{
		ID:          "example_node",
		Name:        "Example Node.js (Example)",
		Description: "MOCK EXAMPLE: A reference Puppeteer script that scrapes example.com",
		Engine:      "nodejs",
		FieldsJson:  `[]`,
		Script: `
// Import puppeteer with Stealth Plugin to bypass bot protections
const puppeteer = require('puppeteer-extra');
const StealthPlugin = require('puppeteer-extra-plugin-stealth');
puppeteer.use(StealthPlugin());

(async () => {
    log("info", "Starting Stealth Puppeteer...");
    
    // Launch headless browser
    const browser = await puppeteer.launch({ 
        headless: true,
        args: ['--no-sandbox', '--disable-setuid-sandbox'] 
    });
    
    try {
        const page = await browser.newPage();
        
        log("info", "Navigating to example.com...");
        await page.goto('https://example.com');
        
        // Extract data
        const title = await page.title();
        const heading = await page.$eval('h1', el => el.innerText);
        
        log("info", "Extracted Title: " + title);
        
        // Save the job using the injected saveJob function
        saveJob({
            title: heading,
            company: "Example Domain",
            url: "https://example.com",
            description: "Mock description for Example Domain. This is a reference implementation."
        });
        
        log("ok", "Successfully extracted and saved data from example.com");
    } catch(err) {
        log("error", "Failed: " + err);
    } finally {
        await browser.close();
    }
})();
`,
	},
}

func SeedScrapers(ctx context.Context, q *Queries) error {
	for _, sc := range defaultScrapers {
		// Attempt to fetch first. If it exists, don't overwrite user's modifications.
		_, err := q.GetDynamicScraper(ctx, sc.ID)
		if err == nil {
			continue // exists
		}

		err = q.UpsertDynamicScraper(ctx, sc)
		if err != nil {
			return fmt.Errorf("seed scrapers failed to upsert %s: %w", sc.ID, err)
		}
	}
	return nil
}
