package contracts_test

// Checks on a report that JSON Schema cannot express. test/report.ts holds the
// same rules.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// reportErrors expects a document that already matches the schema.
func reportErrors(doc any) map[string]bool {
	ids := map[string]bool{}
	payload := doc.(map[string]any)["payload"].(map[string]any)
	snapshot := payload["executionSnapshot"].(map[string]any)
	if snapshot["executionId"] != payload["executionId"] {
		ids["binding@/payload/executionSnapshot/executionId"] = true
	}
	executions, public := map[any]bool{}, map[any]bool{}
	for _, s := range snapshot["steps"].([]any) {
		step := s.(map[string]any)
		if executions[step["stepExecutionId"]] || public[step["stepId"]] {
			ids["unique@/payload/executionSnapshot/steps"] = true
		}
		executions[step["stepExecutionId"]], public[step["stepId"]] = true, true
	}
	seen := map[any]bool{}
	previous := int64(0)
	for i, s := range payload["sourceEvents"].([]any) {
		event := s.(map[string]any)
		sequence, _ := event["executionSequence"].(json.Number).Int64()
		if i > 0 && sequence != previous+1 {
			ids["sequence@/payload/sourceEvents"] = true
		}
		previous = sequence
		if seen[event["eventId"]] {
			ids["unique@/payload/sourceEvents"] = true
		}
		seen[event["eventId"]] = true
		if step, ok := event["stepExecutionId"]; ok && !executions[step] {
			ids[fmt.Sprintf("binding@/payload/sourceEvents/%d/stepExecutionId", i)] = true
		}
	}
	return ids
}

// Every source Event type has exactly one projection, and every public type it
// names exists (ADR-0114).
func TestEverySourceEventHasAProjection(t *testing.T) {
	var registry struct {
		Projections []struct {
			Source string            `json:"source"`
			Public []string          `json:"public"`
			Fields map[string]string `json:"fields"`
			Reason string            `json:"reason"`
		} `json:"projections"`
	}
	readJSON(t, "event-projection.json", &registry)
	var events struct {
		OneOf []struct {
			Properties struct {
				Type struct {
					Const string `json:"const"`
				} `json:"type"`
			} `json:"properties"`
		} `json:"oneOf"`
	}
	readJSON(t, "schemas/report/SourceEvent.json", &events)
	missing := map[string]bool{}
	for _, e := range events.OneOf {
		missing[e.Properties.Type.Const] = true
	}
	var public strings.Builder
	files, _ := filepath.Glob("schemas/events/*.json")
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		public.Write(b)
	}
	for _, p := range registry.Projections {
		if !missing[p.Source] {
			t.Errorf("%s is not a source Event or is listed twice", p.Source)
		}
		delete(missing, p.Source)
		if len(p.Public) == 0 && p.Reason == "" || len(p.Public) > 0 && len(p.Fields) == 0 {
			t.Errorf("%s: says neither which fields it publishes nor why it publishes nothing", p.Source)
		}
		for _, name := range p.Public {
			if !strings.Contains(public.String(), `"`+name+`"`) {
				t.Errorf("%s: public Event %s does not exist", p.Source, name)
			}
		}
	}
	for name := range missing {
		t.Errorf("%s has no projection", name)
	}
}
