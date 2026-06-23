-- name: InsertScrape :execresult
INSERT INTO scrapes (trigger_id, scraper_id) VALUES (?, ?);

-- name: UpdateScrape :exec
UPDATE scrapes
SET finished_at = datetime('now'),
    jobs_found  = ?,
    jobs_new    = ?,
    status      = ?,
    error       = ?
WHERE id = ?;

-- name: CountScrapes :one
SELECT COUNT(*) FROM scrapes;

-- name: ListScrapes :many
SELECT * FROM scrapes ORDER BY started_at DESC LIMIT ? OFFSET ?;

-- name: ListJobsByScrape :many
SELECT * FROM jobs WHERE scrape_id = ? ORDER BY discovered_at DESC LIMIT ? OFFSET ?;

-- name: InsertJob :execresult
INSERT OR IGNORE INTO jobs (hash, scrape_id, title, company, url, source, description, ai_score, ai_summary)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetJob :one
SELECT * FROM jobs WHERE hash = ?;

-- name: ListJobs :many
SELECT * FROM jobs ORDER BY discovered_at DESC LIMIT ? OFFSET ?;

-- name: ListJobsByStatus :many
SELECT * FROM jobs WHERE status = ? ORDER BY discovered_at DESC LIMIT ? OFFSET ?;

-- name: UpdateJobStatus :exec
UPDATE jobs SET status = ?, updated_at = datetime('now') WHERE hash = ?;

-- name: DeleteJob :exec
DELETE FROM jobs WHERE hash = ?;


-- name: EnqueueJob :exec
INSERT INTO ai_queue (job_hash) VALUES (?)
ON CONFLICT(job_hash) DO UPDATE SET
    status      = 'pending',
    retry_count = 0,
    error       = NULL,
    queued_at   = datetime('now');

-- name: EnqueueMissingJobs :execresult
INSERT INTO ai_queue (job_hash)
SELECT hash FROM jobs
WHERE ai_score = 0 AND ai_summary = '' AND hash NOT IN (SELECT job_hash FROM ai_queue)
ON CONFLICT(job_hash) DO UPDATE SET
    status      = 'pending',
    retry_count = 0,
    error       = NULL,
    queued_at   = datetime('now');

-- name: NextPendingAIJob :one
SELECT q.job_hash, j.title, j.company, j.url, j.source, j.description
FROM ai_queue q
JOIN jobs j ON j.hash = q.job_hash
WHERE q.status = 'pending'
ORDER BY q.queued_at ASC
LIMIT 1;

-- name: GetAIQueueStatus :one
SELECT status FROM ai_queue WHERE job_hash = ? LIMIT 1;

-- name: CountPendingAIJobs :one
SELECT COUNT(*) FROM ai_queue WHERE status = 'pending';

-- name: MarkAIJobDone :exec
DELETE FROM ai_queue WHERE job_hash = ?;

-- name: MarkAIJobError :exec
UPDATE ai_queue
SET status = 'error', retry_count = retry_count + 1, error = ?
WHERE job_hash = ?;

-- name: UpdateJobAI :exec
UPDATE jobs
SET ai_score = ?, ai_summary = ?, updated_at = datetime('now')
WHERE hash = ?;

-- name: CountMissingAIJobs :one
SELECT COUNT(*) FROM jobs
WHERE ai_score = 0 AND ai_summary = '' AND hash NOT IN (SELECT job_hash FROM ai_queue);

-- name: ListPendingAIJobs :many
SELECT q.job_hash, j.title, j.company, j.url, j.source, j.description
FROM ai_queue q
JOIN jobs j ON j.hash = q.job_hash
WHERE q.status = 'pending'
ORDER BY q.queued_at ASC
LIMIT ?;

-- name: ResetErrorAIJobs :exec
UPDATE ai_queue SET status = 'pending', retry_count = 0 WHERE status = 'error';

-- name: ListDynamicScrapers :many
SELECT * FROM dynamic_scrapers ORDER BY name ASC;

-- name: GetDynamicScraper :one
SELECT * FROM dynamic_scrapers WHERE id = ?;

-- name: UpsertDynamicScraper :exec
INSERT INTO dynamic_scrapers (id, name, description, engine, script, fields_json, updated_at)
VALUES (?, ?, ?, ?, ?, ?, datetime('now'))
ON CONFLICT(id) DO UPDATE SET
    name = excluded.name,
    description = excluded.description,
    engine = excluded.engine,
    script = excluded.script,
    fields_json = excluded.fields_json,
    updated_at = excluded.updated_at;

-- name: DeleteDynamicScraper :exec
DELETE FROM dynamic_scrapers WHERE id = ?;

-- name: CountErrorAIJobs :one
SELECT COUNT(*) FROM ai_queue WHERE status = 'error';
