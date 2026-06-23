package scraper

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dop251/goja"
)

// DynamicScraper wraps a Javascript string and executes it via goja or nodejs.
type DynamicScraper struct {
	id          string
	name        string
	description string
	engine      string
	script      string
	fieldsJSON  string
}

func NewDynamicScraper(id, name, desc, engine, script, fieldsJSON string) *DynamicScraper {
	return &DynamicScraper{
		id:          id,
		name:        name,
		description: desc,
		engine:      engine,
		script:      script,
		fieldsJSON:  fieldsJSON,
	}
}

func (s *DynamicScraper) ID() string          { return s.id }
func (s *DynamicScraper) Name() string        { return s.name }
func (s *DynamicScraper) Description() string { return s.description }

func (s *DynamicScraper) Fields() []Field {
	fields := []Field{
		{Key: "enabled", Label: "Enabled", Description: "Enable or disable this scraper.", Type: FieldBoolean, Required: true},
	}

	if s.fieldsJSON != "" && s.fieldsJSON != "[]" {
		var extra []Field
		if err := json.Unmarshal([]byte(s.fieldsJSON), &extra); err == nil {
			fields = append(fields, extra...)
		}
	}
	return fields
}

func (s *DynamicScraper) Run(ctx context.Context, cfg map[string]any) error {
	if s.engine == "nodejs" {
		return s.runNodejs(ctx, cfg)
	}
	return s.runGoja(ctx, cfg)
}

func (s *DynamicScraper) runGoja(ctx context.Context, cfg map[string]any) error {
	vm := goja.New()

	gojaCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		<-gojaCtx.Done()
		vm.Interrupt("context cancelled")
	}()

	s.injectStdlib(ctx, vm, cfg)

	_, err := vm.RunString(s.script)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		Log(ctx, "error", fmt.Sprintf("Script error: %v", err))
		return fmt.Errorf("script error: %w", err)
	}

	return nil
}
