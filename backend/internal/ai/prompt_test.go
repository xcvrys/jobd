package ai

import (
	"testing"

	"github.com/xcvrys/jobd/backend/internal/config"
)

func TestBuildPrompt(t *testing.T) {
	cfg := config.AppConfig{
		Keywords:        []string{"Go", "Python"},
		BannedKeywords:  []string{"PHP", "Cobol"},
		BannedCompanies: []string{"Umbrella Corp", "Initech"},
	}

	tests := []struct {
		name     string
		template string
		title       string
		company     string
		url         string
		description string
		want        string
	}{
		{
			name:        "all references",
			template:    "keywords: {{keywords}} | banned: {{banned_keywords}} | companies: {{banned_companies}} | title: {{job_title}} | co: {{job_company}} | url: {{job_url}} | desc: {{job_description}}",
			title:       "Backend Engineer",
			company:     "Acme",
			url:         "https://example.com/job/1",
			description: "Must know Go.",
			want:        "keywords: Go, Python | banned: PHP, Cobol | companies: Umbrella Corp, Initech | title: Backend Engineer | co: Acme | url: https://example.com/job/1 | desc: Must know Go.\n\nYou must respond ONLY with a valid JSON object matching this schema: {\"score\": 8.5, \"summary\": \"Brief explanation\"}.",
		},
		{
			name:     "no references",
			template: "Analyze this job and return JSON with score and summary.",
			title:    "SRE",
			company:  "Foo",
			url:      "https://foo.com",
			want:     "Analyze this job and return JSON with score and summary.\n\nYou must respond ONLY with a valid JSON object matching this schema: {\"score\": 8.5, \"summary\": \"Brief explanation\"}.",
		},
		{
			name:     "empty job fields leave reference blank",
			template: "title: {{job_title}} company: {{job_company}}",
			title:    "",
			company:  "",
			url:      "",
			want:     "title:  company:\n\nYou must respond ONLY with a valid JSON object matching this schema: {\"score\": 8.5, \"summary\": \"Brief explanation\"}.",
		},
		{
			name:     "partial references",
			template: "only {{job_title}} and {{banned_keywords}} matter",
			title:    "DevOps",
			company:  "X",
			url:      "https://x.com",
			want:     "only DevOps and PHP, Cobol matter\n\nYou must respond ONLY with a valid JSON object matching this schema: {\"score\": 8.5, \"summary\": \"Brief explanation\"}.",
		},
		{
			name:     "repeated reference expands every occurrence",
			template: "{{keywords}} are preferred. Seriously, prefer {{keywords}}.",
			title:    "",
			company:  "",
			url:      "",
			want:     "Go, Python are preferred. Seriously, prefer Go, Python.\n\nYou must respond ONLY with a valid JSON object matching this schema: {\"score\": 8.5, \"summary\": \"Brief explanation\"}.",
		},
		{
			name:     "unknown reference passes through unchanged",
			template: "score {{job_title}} — ignore {{unknown_ref}}",
			title:    "SWE",
			company:  "",
			url:      "",
			want:     "score SWE — ignore {{unknown_ref}}\n\nYou must respond ONLY with a valid JSON object matching this schema: {\"score\": 8.5, \"summary\": \"Brief explanation\"}.",
		},
		{
			name:     "multiline template",
			template: "Keywords:\n{{keywords}}\n\nBanned:\n{{banned_keywords}}",
			title:    "",
			company:  "",
			url:      "",
			want:     "Keywords:\nGo, Python\n\nBanned:\nPHP, Cobol\n\nYou must respond ONLY with a valid JSON object matching this schema: {\"score\": 8.5, \"summary\": \"Brief explanation\"}.",
		},
	}

	// Cases that need a different config than the shared one.
	t.Run("empty slices produce empty string", func(t *testing.T) {
		got := buildPrompt("k: {{keywords}} b: {{banned_keywords}}", config.AppConfig{}, "", "", "", "")
		if got != "k:  b:\n\nYou must respond ONLY with a valid JSON object matching this schema: {\"score\": 8.5, \"summary\": \"Brief explanation\"}." {
			t.Errorf("got %q, want empty replacements", got)
		}
	})

	t.Run("single-item slice has no trailing comma", func(t *testing.T) {
		single := config.AppConfig{Keywords: []string{"Rust"}}
		got := buildPrompt("{{keywords}}", single, "", "", "", "")
		if got != "Rust\n\nYou must respond ONLY with a valid JSON object matching this schema: {\"score\": 8.5, \"summary\": \"Brief explanation\"}." {
			t.Errorf("got %q, want %q", got, "Rust\\n\\nYou must respond ONLY with a valid JSON object matching this schema: {\"score\": 8.5, \"summary\": \"Brief explanation\"}.")
		}
	})

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := buildPrompt(tc.template, cfg, tc.title, tc.company, tc.url, tc.description)
			if got != tc.want {
				t.Errorf("got:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}
