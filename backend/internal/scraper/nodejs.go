package scraper

import (
	"bufio"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/xcvrys/jobd/backend/internal/messages"
)

func (s *DynamicScraper) runNodejs(ctx context.Context, cfg map[string]any) error {
	// 1. Prepare global & config JSON to inject
	globalCfg := GetGlobalConfig(ctx)
	cfgJSON, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	globalJSON, err := json.Marshal(map[string]any{
		"keywords":         globalCfg.Keywords,
		"banned_keywords":  globalCfg.BannedKeywords,
		"banned_companies": globalCfg.BannedCompanies,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal global config: %w", err)
	}

	// 2. Create the Node script with prelude
	prelude := fmt.Sprintf(`
const config = JSON.parse('%s');
const global = JSON.parse('%s');

function saveJob(job) { 
	console.log("[BRIDGE_JOB]:" + JSON.stringify(job)); 
}
function log(level, msg) { 
	console.log("[BRIDGE_LOG][" + level + "]:" + msg); 
}
`, string(cfgJSON), string(globalJSON))

	fullScript := prelude + "\n" + s.script

	// 3. Write to temporary file INSIDE the nodejs directory
	// This is crucial so that require() can find the node_modules folder relative to the script.
	tmpFile, err := os.CreateTemp("nodejs", "scraper_*.js")
	if err != nil {
		return fmt.Errorf("failed to create temp script: %w", err)
	}
	tmpName := tmpFile.Name()
	defer os.Remove(tmpName)

	if _, err := tmpFile.WriteString(fullScript); err != nil {
		tmpFile.Close()
		return fmt.Errorf("failed to write temp script: %w", err)
	}
	tmpFile.Close()

	// 4. Run the Node process
	// Since tmpName already includes "nodejs/", we just run it directly.
	cmd := exec.CommandContext(ctx, "node", tmpName)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}
	cmd.Stderr = cmd.Stdout // Merge stderr into stdout

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start node process: %w", err)
	}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()

		if after, ok := strings.CutPrefix(line, "[BRIDGE_JOB]:"); ok {
			jobData := after
			var job map[string]any
			if err := json.Unmarshal([]byte(jobData), &job); err == nil {
				_ = s.parseAndSaveJob(ctx, job)
			}
		} else if strings.HasPrefix(line, "[BRIDGE_LOG]") {
			parts := strings.SplitN(line, "]:", 2)
			if len(parts) == 2 {
				level := strings.TrimPrefix(parts[0], "[BRIDGE_LOG][")
				msg := parts[1]
				Log(ctx, level, msg)
			}
		} else {
			// Normal console.log outputs from the script
			Log(ctx, "info", "[Node] "+line)
		}
	}

	if scanErr := scanner.Err(); scanErr != nil {
		Log(ctx, "error", fmt.Sprintf("failed to read node stdout: %v", scanErr))
	}

	err = cmd.Wait()
	if err != nil {
		return fmt.Errorf("node process error: %w", err)
	}
	return nil
}

// parseAndSaveJob is a helper method extracted for reuse between Goja and Nodejs
func (s *DynamicScraper) parseAndSaveJob(ctx context.Context, job map[string]any) error {
	title, _ := job["title"].(string)
	company, _ := job["company"].(string)
	url, _ := job["url"].(string)
	description, _ := job["description"].(string)

	if title == "" || company == "" || url == "" || description == "" {
		err := fmt.Errorf("missing required job fields (title, company, url, description)")
		Log(ctx, "error", fmt.Sprintf("Failed to save job: %v", err))
		return err
	}

	hashBytes := md5.Sum([]byte(url))
	hashStr := hex.EncodeToString(hashBytes[:])

	_, err := SaveJob(ctx, ScrapedJob{
		Hash:        hashStr,
		Title:       title,
		Company:     company,
		URL:         url,
		Source:      s.id,
		Description: description,
	})
	if err != nil {
		Log(ctx, "error", messages.ScraperFailedSave(s.id, err))
		return err
	}
	return nil
}
