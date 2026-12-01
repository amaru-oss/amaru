package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestChangeEventValidate(t *testing.T) {
	at := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	valid := ChangeEvent{Type: ChangeWorkItem, ResourceType: "work_item", ResourceID: "01J", At: at, Data: []byte(` {"id":"01J"}`)}
	for _, typ := range []string{ChangeWorkPackage, ChangeWorkItem, ChangeAgent, ChangeWorkflow} {
		c := valid
		c.Type = typ
		if err := c.Validate(); err != nil {
			t.Fatalf("%s: %v", typ, err)
		}
	}
	c := valid
	c.CorrelationID = strings.Repeat("k", 200)
	if err := c.Validate(); err != nil {
		t.Fatalf("200-byte correlation id: %v", err)
	}
	for name, mutate := range map[string]func(*ChangeEvent){
		"team type":        func(c *ChangeEvent) { c.Type = "team.changed" },
		"execution type":   func(c *ChangeEvent) { c.Type = "execution.completed" },
		"no resource type": func(c *ChangeEvent) { c.ResourceType = "" },
		"no resource id":   func(c *ChangeEvent) { c.ResourceID = "" },
		"no time":          func(c *ChangeEvent) { c.At = time.Time{} },
		"long correlation": func(c *ChangeEvent) { c.CorrelationID = strings.Repeat("k", 201) },
		"array data":       func(c *ChangeEvent) { c.Data = []byte(`[]`) },
		"no data":          func(c *ChangeEvent) { c.Data = nil },
		"truncated data":   func(c *ChangeEvent) { c.Data = []byte(`{"id":`) },
		"trailing data":    func(c *ChangeEvent) { c.Data = []byte(`{} {}`) },
	} {
		c := valid
		mutate(&c)
		if err := c.Validate(); !errors.Is(err, ErrInvalid) {
			t.Fatalf("%s: %v", name, err)
		}
	}
}
