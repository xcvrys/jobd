<p align="center">
  <img src="images/Vector.svg" alt="Jobd Logo" style="width: 200px; aspect-ratio: 68 / 16;">
</p>
<h1 align="center">AI-Powered Job Deamon</h1>

<table width="100%">
  <tr>
    <td align="center" width="33%"><b>Actions Feed</b></td>
    <td align="center" width="33%"><b>Coding Scraper</b></td>
    <td align="center" width="33%"><b>Job Details</b></td>
  </tr>
  <tr>
    <td><img src="images/actions_feed.jpg" alt="Actions Feed" width="100%"></td>
    <td><img src="images/coding_scraper.jpg" alt="Coding Scraper" width="100%"></td>
    <td><img src="images/job_details.jpg" alt="Job Details" width="100%"></td>
  </tr>
</table>

## What is this project about?

Jobd is an automated system designed to scrape, track, evaluate, and manage job postings. It continuously aggregates job listings from various sources, evaluates them using AI against personalized criteria, and presents them in a modern, real-time web interface.

## What is it?

It is a full-stack web application consisting of:

- **Backend**: A robust, high-performance Go-based service that handles job scheduling, web scraping (via Node.js/Puppeteer and Goja), AI processing, and real-time frontend updates (Server-Sent Events).
- **Frontend**: A highly reactive and fast Single Page Application built with SvelteKit, Tailwind CSS, and shadcn-svelte, offering a seamless interface to browse jobs, manage scraping scripts, and configure the system.
- **Database**: SQLite for persistent storage of jobs and scraping metadata, paired with Redis for message brokering and queue management.

## Why did I create it?

Finding the right job can be an incredibly tedious and time-consuming process. Endless scrolling through job boards, dealing with spam or irrelevant listings, and manually tracking applications is exhausting. I built Jobd to automate the "hunting" part of job hunting. By leveraging AI, the system automatically grades and summarizes job descriptions based on my exact preferences, allowing me to focus only on high-quality opportunities. It's a personal tool to reclaim my time and make the job search hyper-efficient.

## Why did I use these technologies?

- **Go (Backend)**: Go is incredibly fast, memory-efficient, and great for concurrent tasks like web scraping and handling background queues. Since this project is designed to be hosted on constrained hardware, Go's minimal footprint is perfect.
- **SvelteKit & Svelte 5 (Frontend)**: Svelte provides unparalleled performance and reactivity without the overhead of a heavy virtual DOM. It makes handling real-time data streams (like our SSE logs and job updates) effortless and keeps the UI blazing fast.
- **SQLite**: As a personal tool, a full-blown database like PostgreSQL is overkill and consumes too many resources. SQLite is lightweight, requires zero configuration, and is more than capable of handling the data volume of personal job tracking.
- **Redis**: Used as a fast, lightweight message broker for the real-time logs.
- **Docker**: Containerizes the application along with Puppeteer and Chromium, ensuring that the scraping environment is completely reproducible and isolated.

## Where will it run?

Jobd is designed to be self-hosted on a **Raspberry Pi** (or any lightweight Linux server/VPS). The technology stack was deliberately chosen to be resource-efficient, allowing it to run smoothly on low-power ARM devices 24/7.

## How to run the project

The entire application is containerized and can be launched with Docker Compose.

### Prerequisites

- Docker and Docker Compose installed on your host machine.

### Quick Start

1. Clone the repository.
2. Ensure port `3000` (Backend), `3001` (Frontend), and `6379` (Redis) are available.
3. Start the application:
   ```bash
   docker compose up -d
   ```
4. Access the frontend interface at `http://localhost:3001`.

_Note: For local development, you can run the services individually. See `backend/README.md` and `frontend/README.md` for detailed development instructions._

## Architecture Decisions

- **AI Worker Queue**: AI evaluations can be slow and unpredictable (due to rate limits or API latency). I decoupled the scraping process from the AI evaluation by using an asynchronous queue. This ensures scraping finishes as quickly as possible, while AI processing happens reliably in the background. _(Note: The queue is built in SQLite instead of Redis because the AI provider API rate limits are the bottleneck, not database throughput. SQLite guarantees durability and relational integrity across container restarts.)_
- **Real-time Updates (SSE)**: Instead of the frontend constantly polling the backend for new jobs or scrape logs, I implemented Server-Sent Events (SSE). This provides instant feedback when a new job is found or AI evaluation completes, creating a very snappy user experience.
- **Dynamic JS Scrapers in the Database**: Job boards constantly change their DOM structures. Instead of hardcoding scrapers in the backend repository, I implemented a dynamic scraping engine that executes JavaScript scripts (via `goja` and `Puppeteer`) and stores them directly in the database. Since this is a personal project, I wanted the fastest way to achieve the goal with fewer things to worry about. I never planned to maintain a large library of scrapers, so saving them in the DB and editing them via the frontend UI is the most efficient workflow.
  _Note: The actual scraper scripts are not included in this repository, and they may or may not be added in the future._
