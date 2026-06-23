# Jobd Frontend

This is the frontend application for **Jobd**, a system for scraping, tracking, and analyzing job postings using AI.

## 🛠️ Tech Stack

- **Framework:** [SvelteKit](https://kit.svelte.dev/) with [Svelte 5](https://svelte.dev/)
- **Language:** TypeScript
- **Styling:** [Tailwind CSS 4](https://tailwindcss.com/)
- **UI Components:** [shadcn-svelte](https://shadcn-svelte.com/)
- **Data Tables & Virtualization:** `@tanstack/table-core`, `@tanstack/svelte-virtual`
- **Forms & Validation:** `sveltekit-superforms`, `zod`, `formsnap`
- **Code Editor (for scripts):** `svelte-codemirror-editor`

## 📁 Project Structure

The project follows a standard SvelteKit directory structure, utilizing route groups and library aliases.

```text
frontend/
├── src/
│   ├── lib/
│   │   ├── api.ts              # API client utilities connecting to backend /api/v1
│   │   ├── types.ts            # Core TypeScript domain models (Job, Scrape, LogEvent, etc.)
│   │   ├── stores/             # Svelte 5 rune-based global stores (events, logs, settings)
│   │   └── components/         # Reusable UI components
│   │       ├── ui/             # shadcn-svelte primitive components
│   │       ├── jobs/           # Job listing specific components (DataTable, Filters, DetailPanel)
│   │       └── ...             # Other domain components (scans, scripts, settings, sidebar)
│   │
│   ├── routes/
│   │   ├── (app)/              # Main application layout with Sidebar (initialized)
│   │   │   ├── jobs/           # Main interactive job listing with virtualized table & split pane
│   │   │   ├── job/            # Individual job detail view
│   │   │   ├── scans/          # Overview of scraping tasks and status
│   │   │   ├── scripts/        # Management of dynamic scrapers (using CodeMirror)
│   │   │   └── settings/       # App and scraper configuration
│   │   │
│   │   ├── onboarding/         # Initial setup flow (triggers on 503 setup_required from API)
│   │   └── api/                # SvelteKit server endpoints/proxies
│   │
│   ├── app.html                # Main HTML entry point
│   └── hooks.client.ts         # Client-side SvelteKit hooks
│
└── package.json                # Dependencies and scripts
```

## 🏗️ Technical Architecture & Patterns

### 1. **State Management & Reactivity**

The application relies extensively on **Svelte 5 Runes** (`$state`, `$derived`, `$effect`) for both local component state and global stores.

- **`EventStore`**: Manages real-time Server-Sent Events (SSE) or WebSockets from the backend, keeping job statuses, AI scores, and system logs updated in real-time without full page reloads.
- **`JobsState`**: Encapsulates complex state logic for the main jobs table, including pagination, infinite loading, row selection, and surgical in-place updates.

### 2. **Data Fetching & API**

Data fetching primarily occurs through SvelteKit `+page.server.ts` load functions for initial rendering, supplemented by client-side fetches for pagination (infinite scrolling) and real-time updates. The `src/lib/api.ts` provides a consistent wrapper for HTTP requests to the `/api/v1` backend endpoints, handling edge cases like redirection to onboarding upon a `503 setup_required` error.

### 3. **Performance & Virtualization**

The `jobs` route employs `@tanstack/svelte-virtual` alongside `@tanstack/table-core` to efficiently render massive lists of job postings without degrading DOM performance. It utilizes a split-pane layout to browse the list and view job details side-by-side.

### 4. **Dynamic Scraper Editing**

The application allows users to create and edit dynamic web scrapers directly in the browser. This is powered by `svelte-codemirror-editor` with syntax highlighting and linting configured for JavaScript/JSON.

## 🚀 Getting Started

### Prerequisites

- [Node.js](https://nodejs.org/) (v20+ recommended)
- [Bun](https://bun.sh/) or npm (Bun lockfile is present in the repository)

### Installation

1. Install dependencies:

   ```bash
   bun install
   # or npm install
   ```

2. Start the development server:
   ```bash
   npm run dev
   ```

### Scripts

- `npm run dev`: Starts Vite dev server.
- `npm run build`: Builds the app for production.
- `npm run preview`: Previews the production build locally.
- `npm run lint`: Runs ESLint and Prettier checks.
- `npm run format`: Formats code using Prettier.
- `npm run check`: Runs Svelte type checking.
