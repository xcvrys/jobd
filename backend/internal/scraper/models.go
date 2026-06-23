package scraper

import (
	"context"
	"fmt"
)

type LogFunc func(level, msg string)

type ctxLogKey struct{}

// WithLog attaches a log callback to ctx. Scrapers call Log() to emit user-visible messages.
func WithLog(ctx context.Context, fn LogFunc) context.Context {
	return context.WithValue(ctx, ctxLogKey{}, fn)
}

// Log calls the LogFunc attached to ctx, if any.
func Log(ctx context.Context, level, msg string) {
	if fn, ok := ctx.Value(ctxLogKey{}).(LogFunc); ok {
		fn(level, msg)
	}
}

type ScrapedJob struct {
	Hash        string
	Title       string
	Company     string
	URL         string
	Source      string
	Description string
}

// JobWriter accepts jobs emitted by a scraper during a run.
type JobWriter interface {
	SaveJob(ctx context.Context, job ScrapedJob) (isNew bool, err error)
}

type ctxJobWriterKey struct{}

// WithJobWriter attaches a JobWriter to ctx. The scheduler calls this before sc.Run().
func WithJobWriter(ctx context.Context, w JobWriter) context.Context {
	return context.WithValue(ctx, ctxJobWriterKey{}, w)
}

func SaveJob(ctx context.Context, job ScrapedJob) (bool, error) {
	w, ok := ctx.Value(ctxJobWriterKey{}).(JobWriter)
	if !ok || w == nil {
		return false, nil
	}
	return w.SaveJob(ctx, job)
}

// GlobalConfig provides global app settings to scrapers.
type GlobalConfig struct {
	Keywords        []string `json:"keywords"`
	BannedKeywords  []string `json:"banned_keywords"`
	BannedCompanies []string `json:"banned_companies"`
}

type ctxGlobalConfigKey struct{}

// WithGlobalConfig attaches a GlobalConfig to ctx.
func WithGlobalConfig(ctx context.Context, c GlobalConfig) context.Context {
	return context.WithValue(ctx, ctxGlobalConfigKey{}, c)
}

// GetGlobalConfig reads GlobalConfig from ctx.
func GetGlobalConfig(ctx context.Context) GlobalConfig {
	c, _ := ctx.Value(ctxGlobalConfigKey{}).(GlobalConfig)
	return c
}

type FieldType string

const (
	FieldText     FieldType = "text"
	FieldNumber   FieldType = "number"
	FieldBoolean  FieldType = "boolean"
	FieldPassword FieldType = "password"
)

type Field struct {
	Key         string    `json:"key"`
	Label       string    `json:"label"`
	Description string    `json:"description"`
	Type        FieldType `json:"type"`
	Required    bool      `json:"required"`
	// Number constraints (FieldNumber only)
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
	// Length constraints (FieldText / FieldPassword only)
	MinLen *int `json:"min_len,omitempty"`
	MaxLen *int `json:"max_len,omitempty"`
}

type Scraper interface {
	ID() string
	Name() string
	Description() string
	Fields() []Field
	Run(ctx context.Context, cfg map[string]any) error
}

func Ptr[T any](v T) *T { return new(v) }

// Coerce validates raw values against the scraper's field schema and returns a
// cleaned, correctly-typed value map plus per-field error messages. The
// universal "enabled" flag is always present in the output. Required fields are
// only enforced when enabled is true.
func Coerce(s Scraper, raw map[string]any) (map[string]any, map[string]string) {
	clean := map[string]any{}
	errs := map[string]string{}

	enabled, _ := raw["enabled"].(bool)
	clean["enabled"] = enabled

	for _, f := range s.Fields() {
		v, present := raw[f.Key]
		if !present || v == nil || v == "" {
			if f.Required && enabled {
				errs[f.Key] = "required"
			}
			continue
		}
		switch f.Type {
		case FieldText, FieldPassword:
			sv, ok := v.(string)
			if !ok {
				errs[f.Key] = "must be text"
				continue
			}
			if f.MinLen != nil && len(sv) < *f.MinLen {
				errs[f.Key] = fmt.Sprintf("must be at least %d characters", *f.MinLen)
				continue
			}
			if f.MaxLen != nil && len(sv) > *f.MaxLen {
				errs[f.Key] = fmt.Sprintf("must be at most %d characters", *f.MaxLen)
				continue
			}
			clean[f.Key] = sv
		case FieldNumber:
			nv, ok := v.(float64) // JSON numbers decode to float64
			if !ok {
				errs[f.Key] = "must be a number"
				continue
			}
			if f.Min != nil && nv < *f.Min {
				errs[f.Key] = fmt.Sprintf("must be at least %g", *f.Min)
				continue
			}
			if f.Max != nil && nv > *f.Max {
				errs[f.Key] = fmt.Sprintf("must be at most %g", *f.Max)
				continue
			}
			clean[f.Key] = nv
		case FieldBoolean:
			bv, ok := v.(bool)
			if !ok {
				errs[f.Key] = "must be true or false"
				continue
			}
			clean[f.Key] = bv
		}
	}
	
	// Track known fields so we don't accidentally copy uncoerced empty values
	known := map[string]bool{"enabled": true}
	for _, f := range s.Fields() {
		known[f.Key] = true
	}

	// Copy over any unknown fields
	for k, v := range raw {
		if !known[k] {
			clean[k] = v
		}
	}

	return clean, errs
}
