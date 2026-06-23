package db

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	mrand "math/rand"
)

var (
	seedTitles = []string{
		"Senior Go Engineer",
		"Fullstack Developer (React + Node.js)",
		"Frontend Engineer (TypeScript / React)",
		"Mobile Developer (React Native)",
		"Senior TypeScript Engineer",
		"React Native Developer",
		"Frontend Developer (React)",
		"Fullstack Engineer (Vue + Go)",
		"Senior React Developer",
		"Web Developer",
		"iOS Developer (Swift / React Native)",
		"Junior Frontend Developer",
		"Staff Frontend Engineer",
		"Platform Engineer (Go)",
		"Software Engineer — Web",
		"Lead React Developer",
		"Full Stack Engineer (Next.js)",
		"Backend Developer (Node.js / TypeScript)",
		"Mobile Engineer (React Native / Expo)",
		"TypeScript / Node.js Developer",
		"Senior Software Engineer (Go / Kubernetes)",
		"Frontend Architect (React / Design Systems)",
		"Backend Engineer (Go + gRPC)",
		"Full Stack Developer (SvelteKit + Go)",
		"Software Engineer (TypeScript / GraphQL)",
	}

	seedCompanies = []string{
		"Allegro", "Docplanner", "CD Projekt", "Booksy", "Netguru",
		"Infermedica", "OLX Group", "Boldare", "EPAM Poland", "Brainly",
		"Polidea", "SoftServe", "Saleor Commerce", "Merixstudio", "Reef Finance",
		"Accenture Poland", "Contentful", "Stonly", "Packhelp", "Zowie",
		"Clearcode", "Deloitte Digital", "PGS Software", "Spartez", "Liki Mobile",
	}

	seedSources = []string{"pracujpl", "pracujpl", "pracujpl", "linkedin"}

	seedStatuses = []string{"new", "new", "new", "new", "new", "saved", "rejected"}

	seedSummaries = []string{
		"Strong match. Remote-friendly, TypeScript throughout, aligns well with keywords.",
		"Good fit for fullstack and web keywords. GraphQL API, hybrid work model.",
		"Solid TypeScript and web match. Mostly frontend tooling, React-heavy.",
		"Direct mobile keyword match. Cross-platform React Native, TypeScript, REST APIs.",
		"Excellent TypeScript and fullstack match. Node.js backend, React frontend, fully remote.",
		"Partial match. Framework doesn't fully align but TypeScript and web keywords hit.",
		"Strong frontend and web match. Large-scale React app, design system work, remote.",
		"Decent match on fullstack keyword. Tech stack partially overlaps with target skills.",
		"Strong web and frontend match. React 18, TypeScript strict mode, client-facing product.",
		"General web keyword match. Mixed legacy stack lowers the score.",
		"Partial mobile match. Native-first role, cross-platform is secondary.",
		"Web and frontend keyword hit but seniority level doesn't match expectations.",
		"Great match on architecture and scale. TypeScript monorepo, distributed team.",
		"Go backend role, peripheral match. Strong infra focus, less product work.",
		"Broad web match. Greenfield product, TypeScript + React, startup environment.",
		"Excellent match. Go microservices, Kubernetes, fully remote, strong OSS culture.",
		"Top match. SvelteKit + Go stack, product-led company, senior IC track.",
		"Very strong match. TypeScript strict, GraphQL schema-first, European remote.",
		"High match. React design system role, Storybook, cross-functional team.",
		"Low match. .NET-heavy backend, React only on the periphery.",
	}

	// seedScores pairs deterministic scores with summaries to avoid fully random noise.
	seedScores = []float64{
		9.1, 8.4, 7.8, 8.9, 9.3,
		6.2, 8.1, 5.7, 8.6, 4.3,
		5.1, 4.8, 8.8, 5.5, 7.2,
		9.4, 9.7, 9.0, 8.3, 2.1,
	}
)

func randomHex() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Seed inserts 20 randomized sample jobs, always appending to existing data.
func Seed(ctx context.Context, q *Queries) error {
	result, err := q.InsertScrape(ctx, InsertScrapeParams{TriggerID: "seed", ScraperID: "seed"})
	if err != nil {
		return fmt.Errorf("seed scrape: %w", err)
	}
	scrapeID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("seed scrape id: %w", err)
	}
	if err := q.UpdateScrape(ctx, UpdateScrapeParams{
		JobsFound: 20,
		JobsNew:   20,
		Status:    "done",
		ID:        scrapeID,
	}); err != nil {
		return fmt.Errorf("seed scrape update: %w", err)
	}

	for i := range 20 {
		id := randomHex()
		source := seedSources[mrand.Intn(len(seedSources))]
		status := seedStatuses[mrand.Intn(len(seedStatuses))]
		score := seedScores[i%len(seedScores)]

		result, err := q.InsertJob(ctx, InsertJobParams{
			Hash:      id,
			ScrapeID:  scrapeID,
			Title:     "[MOCK] " + seedTitles[i%len(seedTitles)],
			Company:   seedCompanies[mrand.Intn(len(seedCompanies))] + " (Example)",
			Url:       fmt.Sprintf("https://%s.com/jobs/mock-%s", source, id),
			Source:    source,
			AiScore:   score,
			AiSummary: "[MOCK] " + seedSummaries[i%len(seedSummaries)],
		})
		if err != nil {
			return err
		}
		if _, err := result.RowsAffected(); err != nil {
			return err
		}
		if status != "new" {
			if err := q.UpdateJobStatus(ctx, UpdateJobStatusParams{
				Hash:   id,
				Status: status,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}
