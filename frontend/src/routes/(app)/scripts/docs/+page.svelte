<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import { ArrowLeft } from '@lucide/svelte';
</script>

<div class="flex flex-col flex-1 min-h-0 bg-background overflow-y-auto">
	<!-- Header -->
	<header
		class="flex items-center gap-4 border-b px-4 py-4 md:px-8 md:py-5 shrink-0 sticky top-0 bg-background z-10"
	>
		<Button variant="ghost" size="icon" href="/scripts" aria-label="Back to Scripts">
			<ArrowLeft class="h-4 w-4" />
		</Button>
		<div>
			<h1 class="text-2xl font-bold">Scraper Documentation</h1>
			<p class="text-sm text-muted-foreground mt-0.5">
				Learn how to write Goja and Node.js custom scrapers.
			</p>
		</div>
	</header>

	<div class="mx-auto max-w-4xl w-full p-4 md:p-8 space-y-12 pb-24">
		<!-- Section 1: Intro -->
		<section class="space-y-4">
			<h2 class="text-2xl font-semibold border-b pb-2">Overview</h2>
			<p class="text-muted-foreground leading-relaxed">
				JobD supports two distinct execution engines for custom scrapers.
				<strong>Goja</strong> is a lightweight ES6 engine built into Go, perfect for interacting
				with REST APIs or parsing simple JSON.
				<strong>Node.js</strong> is a full-blown JavaScript runtime equipped with
				<code>puppeteer-extra</code>, perfect for launching headless browsers and bypassing bot
				protections.
			</p>
			<p class="text-muted-foreground leading-relaxed">
				Both engines share an identical <strong>Bridge API</strong>. This means functions like
				<code>saveJob()</code>
				or reading <code>config</code> work exactly the same regardless of which engine you choose.
			</p>
		</section>

		<!-- Section 2: Injected APIs -->
		<section class="space-y-4">
			<h2 class="text-2xl font-semibold border-b pb-2">The Bridge API</h2>
			<p class="text-muted-foreground leading-relaxed">
				The following variables and functions are automatically injected into your script at
				runtime:
			</p>

			<div class="space-y-6 mt-4">
				<div class="border rounded-lg p-4 bg-muted/30">
					<h3 class="font-bold text-lg font-mono text-primary">config</h3>
					<p class="text-sm text-muted-foreground mt-1">
						An object containing all values defined in your custom Fields Schema.
					</p>
					<pre class="bg-muted p-2 rounded mt-2 text-xs"><code
							>let cookie = config.session_cookie;</code
						></pre>
				</div>

				<div class="border rounded-lg p-4 bg-muted/30">
					<h3 class="font-bold text-lg font-mono text-primary">global</h3>
					<p class="text-sm text-muted-foreground mt-1">
						An object containing your Global App Settings.
					</p>
					<pre class="bg-muted p-2 rounded mt-2 text-xs"><code
							>let keywords = global.keywords; // string[]
let banned = global.banned_companies; // string[]</code
						></pre>
				</div>

				<div class="border rounded-lg p-4 bg-muted/30">
					<h3 class="font-bold text-lg font-mono text-primary">saveJob(job)</h3>
					<p class="text-sm text-muted-foreground mt-1">
						Saves a scraped job to the database. Required fields: <code
							>title, company, url, description</code
						>.
					</p>
					<pre class="bg-muted p-2 rounded mt-2 text-xs">
            <code>
saveJob(&#123;
  title: "Software Engineer",
  company: "Google",
  url: "https://example.com/job",
  description: "Job requirements and benefits go here."
&#125;);</code
						></pre>
				</div>

				<div class="border rounded-lg p-4 bg-muted/30">
					<h3 class="font-bold text-lg font-mono text-primary">log(level, message)</h3>
					<p class="text-sm text-muted-foreground mt-1">
						Streams real-time logs to the frontend UI. Levels: <code
							>info, ok, warn, error, debug</code
						>.
					</p>
					<pre class="bg-muted p-2 rounded mt-2 text-xs"><code
							>log("ok", "Successfully extracted 15 jobs");</code
						></pre>
				</div>
			</div>
		</section>

		<!-- Section 3: Goja specific -->
		<section class="space-y-4">
			<h2 class="text-2xl font-semibold border-b pb-2">Goja Standard Library</h2>
			<p class="text-muted-foreground leading-relaxed">
				Because Goja is a lightweight sandbox, it does not support <code>require()</code>. Instead,
				we inject custom Go functions to help you scrape.
			</p>

			<ul class="list-disc list-inside space-y-2 text-sm text-muted-foreground ml-4">
				<li>
					<code>httpGet(url string)</code>: Performs a basic HTTP GET request and returns the string
					response body.
				</li>
				<li><code>sleep(ms int)</code>: Pauses execution for a set amount of milliseconds.</li>
				<li>
					<code>extractText(html, selector)</code>: Uses GoQuery (jQuery equivalent) to parse HTML
					and extract text from a CSS selector.
				</li>
				<li><code>btoa(str)</code> / <code>atob(str)</code>: Base64 encoding and decoding.</li>
				<li><code>md5(str)</code>: MD5 hashing utility.</li>
			</ul>

			<div class="mt-4">
				<h4 class="font-semibold mb-2">Goja Example (API Scraping)</h4>
				<pre class="bg-muted p-4 rounded text-sm overflow-x-auto"><code
						>// Goja scripts run synchronously
log("info", "Fetching jobs...");
let responseBody = httpGet("https://api.example.com/jobs");
let data = JSON.parse(responseBody);

for (let i = 0; i &lt; data.jobs.length; i++) &#123;
    let job = data.jobs[i];
    saveJob(&#123;
        title: job.title,
        company: job.company_name,
        url: job.url,
        description: job.description
    &#125;);
&#125;
log("ok", "Finished!");</code
					></pre>
			</div>
		</section>

		<!-- Section 4: Node.js specific -->
		<section class="space-y-4">
			<h2 class="text-2xl font-semibold border-b pb-2">Node.js Engine (Puppeteer)</h2>
			<p class="text-muted-foreground leading-relaxed">
				The Node.js engine writes your script to a temporary file and spawns a full Node child
				process. This gives you access to a fully stocked <code>node_modules</code> directory pre-installed
				with industry-standard scraping tools.
			</p>

			<h3 class="text-lg font-semibold mt-4">Available Packages (via <code>require</code>)</h3>
			<ul class="list-disc list-inside space-y-2 text-sm text-muted-foreground ml-4 mb-4">
				<li>
					<code>puppeteer-extra</code> & <code>puppeteer-extra-plugin-stealth</code>: For evading
					bot detection.
				</li>
				<li><code>axios</code>: For robust HTTP networking.</li>
				<li><code>cheerio</code>: For fast, lightweight HTML DOM parsing.</li>
				<li><code>dayjs</code>: For date and time parsing.</li>
			</ul>

			<h4 class="font-semibold mb-2 mt-6">Node.js Example (Stealth Puppeteer)</h4>
			<pre class="bg-muted p-4 rounded text-sm overflow-x-auto"><code
					>// Node.js scripts can be asynchronous!
const puppeteer = require('puppeteer-extra');
const StealthPlugin = require('puppeteer-extra-plugin-stealth');
puppeteer.use(StealthPlugin());

(async () => &#123;
    log("info", "Launching Stealth Chrome...");
    const browser = await puppeteer.launch(&#123; 
        headless: true, 
        args: ['--no-sandbox', '--disable-setuid-sandbox'] 
    &#125;);
    
    try &#123;
        const page = await browser.newPage();
        await page.goto('https://example.com/jobs');
        
        // Wait for React to load
        await page.waitForSelector('.job-card');
        
        // Extract data inside the browser context
        const jobs = await page.$$eval('.job-card', cards => &#123;
            return cards.map(card => (&#123;
                title: card.querySelector('h2').innerText,
                company: card.querySelector('.company').innerText,
                url: card.querySelector('a').href,
                description: card.querySelector('.description').innerText
            &#125;));
        &#125;);
        
        // Save using the Bridge API
        jobs.forEach(job => &#123;
            saveJob(&#123;
                title: job.title,
                company: job.company,
                url: job.url,
                description: job.description
            &#125;);
        &#125;);
        
        log("ok", `Scraped $&#123;jobs.length&#125; jobs successfully!`);
    &#125; catch (e) &#123;
        log("error", "Scraper crashed: " + e.message);
    &#125; finally &#123;
        await browser.close();
    &#125;
&#125;)();</code
				></pre>
		</section>
	</div>
</div>
