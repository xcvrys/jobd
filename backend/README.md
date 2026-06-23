# Jobd Backend

Jobd Backend is a robust Go-based service designed to automate job listing aggregation, evaluation, and management. It features a built-in scheduling system, pluggable JavaScript/Node.js scrapers, AI-driven job evaluation, and real-time frontend updates via Server-Sent Events (SSE).

## 🏗 Architecture & Tech Stack

- **Framework**: [Fiber v2](https://gofiber.io/) - Fast and lightweight HTTP framework for Go.
- **Database**: **SQLite** (via `modernc.org/sqlite` pure Go driver). SQL generation is handled natively using [sqlc](https://sqlc.dev/).
- **In-Memory Store**: **Redis** (via `go-redis/v9`) - Used for real-time logs and message brokering.
- **Scraping Engine**:
  - Dynamic JavaScript execution using `goja`.
  - External Node.js scrapers utilizing Puppeteer/Chromium.
- **AI Integration**: Built-in AI worker queue that grades and summarizes job descriptions using configurable providers (e.g., OpenRouter).
- **Scheduling**: Automated scraping and processing runs managed by `cron/v3`.

## 📂 Project Structure

```
backend/
├── cmd/
│   └── jobd/            # Application entry point (main.go)

├── internal/            # Core application logic
│   ├── ai/              # AI processing worker, rate limiting, and prompts
│   ├── api/             # Fiber HTTP routes and handlers
│   ├── config/          # Configuration loading and persistence (config.json)
│   ├── db/              # sqlc generated code, models, and connection pool
│   ├── logger/          # Application logging, rotation, and log streaming
│   ├── messages/        # Centralized message templates and constants
│   ├── scheduler/       # Cron-based background task scheduler
│   ├── scraper/         # Scraping engine (Node.js & Goja execution)
│   └── sse/             # Server-Sent Events broker for real-time frontend updates

├── e2e/                 # End-to-end integration tests
├── nodejs/              # Node.js dependencies for external scrapers
├── Dockerfile           # Multi-stage Docker build with Go and Chromium
├── Makefile             # Development commands
├── config.json          # Default configuration file
└── sqlc.yaml            # sqlc configuration for generating DB code
```

## 🗄️ Database Schema

The backend uses a relational SQLite database (`jobd.db`) with the following core entities:

- **`jobs`**: Central table containing job details (title, company, description, url) and AI evaluation results (score, summary).
- **`scrapes`**: Metadata about individual scraping runs (status, duration, jobs found).
- **`ai_queue`**: An asynchronous queue for pending AI evaluations. _(Note: SQLite is used here instead of Redis because the AI provider API rate limits are the bottleneck, not database throughput. SQLite guarantees durability and relational integrity with the `jobs` table across container restarts.)_
- **`dynamic_scrapers`**: Stores user-defined, dynamic JS scripts for custom scrapers.

## ⚙️ Configuration

The application is configured primarily through `config.json`. Key settings include:

- **Server**: `port` (default `3000`), `cors_origin`.
- **Database**: `db_path` (default `jobd.db`), `redis_addr`.
- **AI Settings**: `ai_enabled`, `ai_provider`, `ai_model`, `ai_prompt`, rate limits.
- **Filters**: `keywords`, `banned_keywords`, `banned_companies`.
- **Scrapers & Schedule**: `scrapers` toggles and `schedule.cron` configuration.

Environment variables:

- `CONFIG_PATH`: Override the path to `config.json` (default: `./config.json`)
- `LOG_PATH`: Override the application log file location.

## 🚀 Local Development Setup

### Prerequisites

- [Go](https://golang.org/) 1.26.1+
- [Redis](https://redis.io/) running locally (default: `localhost:6379`)
- [Node.js](https://nodejs.org/) and NPM (for Puppeteer scrapers)
- [sqlc](https://sqlc.dev/) (optional, for regenerating DB code)

### Getting Started

1. **Install Dependencies** (for Go and Node.js scrapers):

   ```bash
   make prepare
   ```

2. **Generate Database Code** (if schema or queries modified):

   ```bash
   make sqlc
   ```

3. **Run the Application**:
   ```bash
   make run
   ```
   _(Note: For local development with hot reload, you can run [`air`](https://github.com/air-verse/air) instead of `make run`.)_

### Makefile Commands

- `make prepare`: Install all packages for Node.js and Go.
- `make build`: Compile the Go binary.
- `make run`: Build and run the server.
- `make test`: Run the standard Go unit test suite.
- `make test-e2e`: Execute end-to-end tests.
- `make lint`: Run `go vet`.
- `make clean`: Remove generated binaries.

## 🐳 Docker Deployment

The provided `Dockerfile` leverages a multi-stage build:

1. Compiles the Go binary.
2. Installs Node.js NPM modules.
3. Packages everything into an Alpine-based runtime image with bundled `nodejs`, `npm`, and `chromium` for headless scraping.
4. Exposes a `/app/data` volume for persisting the database, configuration, and logs using environment variables (`CONFIG_PATH`, `LOG_PATH`, `DB_PATH`).

**To build the Docker image:**

```bash
docker build -t jobd-backend .
```
