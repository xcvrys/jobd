CREATE TABLE IF NOT EXISTS scrapes (
    id          INTEGER  PRIMARY KEY AUTOINCREMENT,
    trigger_id  TEXT     NOT NULL DEFAULT '',
    scraper_id  TEXT     NOT NULL,
    started_at  DATETIME NOT NULL DEFAULT (datetime('now')),
    finished_at DATETIME,
    jobs_found  INTEGER  NOT NULL DEFAULT 0,
    jobs_new    INTEGER  NOT NULL DEFAULT 0,
    status      TEXT     NOT NULL DEFAULT 'running',
    error       TEXT
);

CREATE TABLE IF NOT EXISTS jobs (
    hash          TEXT    PRIMARY KEY,
    scrape_id     INTEGER NOT NULL REFERENCES scrapes(id),
    title         TEXT    NOT NULL,
    company       TEXT    NOT NULL,
    url           TEXT    NOT NULL,
    source        TEXT    NOT NULL,
    description   TEXT    NOT NULL DEFAULT '',
    ai_score      REAL    NOT NULL DEFAULT 0,
    ai_summary    TEXT    NOT NULL DEFAULT '',
    status        TEXT    NOT NULL DEFAULT 'new',
    discovered_at DATETIME NOT NULL DEFAULT (datetime('now')),
    updated_at    DATETIME NOT NULL DEFAULT (datetime('now'))
);


CREATE TABLE IF NOT EXISTS ai_queue (
    job_hash     TEXT PRIMARY KEY REFERENCES jobs(hash) ON DELETE CASCADE,
    status       TEXT    NOT NULL DEFAULT 'pending',
    retry_count  INTEGER NOT NULL DEFAULT 0,
    error        TEXT,
    queued_at    DATETIME NOT NULL DEFAULT (datetime('now')),
    processed_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);
CREATE INDEX IF NOT EXISTS idx_jobs_scrape_id ON jobs(scrape_id);
CREATE INDEX IF NOT EXISTS idx_jobs_discovered_at ON jobs(discovered_at DESC);
CREATE INDEX IF NOT EXISTS idx_ai_queue_status_queued_at ON ai_queue(status, queued_at ASC);

-- Purge legacy done jobs
DELETE FROM ai_queue WHERE status = 'done';

CREATE TABLE IF NOT EXISTS dynamic_scrapers (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL,
    engine      TEXT NOT NULL DEFAULT 'goja',
    script      TEXT NOT NULL,
    fields_json TEXT NOT NULL DEFAULT '[]',
    created_at  DATETIME NOT NULL DEFAULT (datetime('now')),
    updated_at  DATETIME NOT NULL DEFAULT (datetime('now'))
);
