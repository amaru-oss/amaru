// Package agentdef reads and writes an Agent definition in its text form: the reviewable YAML
// file a Project keeps at .amaru/agents/<id>.yaml (ADR-0043, ADR-0074). It decodes strictly,
// hands the result to domain.Agent.Validate and returns nothing that did not pass.
//
// It reads and writes bytes, not files. The revision, content hash and timestamps of an Agent
// are recorded by the Platform and never appear in the file.
package agentdef

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"go.yaml.in/yaml/v3"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

// SchemaVersion is the only file format this build reads and writes.
const SchemaVersion = 1

// MaxBytes bounds a definition file; an Agent's largest field, instructions, is 16000 characters.
const MaxBytes = 128 << 10

// ErrFormat wraps every refusal of the text form; it is a domain.ErrInvalid.
var ErrFormat = fmt.Errorf("%w: agent format", domain.ErrInvalid)

// file is the YAML shape. Field names follow the Agent API contract.
type file struct {
	SchemaVersion         int               `yaml:"schemaVersion"`
	ID                    string            `yaml:"id"`
	Name                  string            `yaml:"name"`
	Role                  string            `yaml:"role,omitempty"`
	Instructions          string            `yaml:"instructions"`
	RequestedCapabilities []string          `yaml:"requestedCapabilities,omitempty"`
	ProviderPreference    []string          `yaml:"providerPreference,omitempty"`
	Model                 string            `yaml:"model,omitempty"`
	Models                map[string]string `yaml:"models,omitempty"`
	WorktreeWrite         bool              `yaml:"worktreeWrite,omitempty"`
	WorktreeCommands      []string          `yaml:"worktreeCommands,omitempty"`
	Status                string            `yaml:"status,omitempty"`
}

// Parse decodes one Agent definition. An omitted status means active. Unknown fields, anchors,
// aliases, a second document, a missing or other schemaVersion and an invalid Agent are refused.
func Parse(data []byte) (domain.Agent, error) {
	if len(data) > MaxBytes {
		return domain.Agent{}, fmt.Errorf("%w: definition is larger than %d bytes", ErrFormat, MaxBytes)
	}
	if err := refuseAliases(data); err != nil {
		return domain.Agent{}, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var f file
	if err := dec.Decode(&f); err != nil {
		if errors.Is(err, io.EOF) {
			return domain.Agent{}, fmt.Errorf("%w: empty definition", ErrFormat)
		}
		return domain.Agent{}, fmt.Errorf("%w: %v", ErrFormat, err)
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return domain.Agent{}, fmt.Errorf("%w: one definition per file", ErrFormat)
	}
	if f.SchemaVersion != SchemaVersion {
		return domain.Agent{}, fmt.Errorf("%w: schemaVersion must be %d, got %d; an earlier format needs an explicit migration", ErrFormat, SchemaVersion, f.SchemaVersion)
	}
	a := domain.Agent{
		ID: f.ID, Name: f.Name, Role: f.Role, Instructions: f.Instructions,
		ProviderPreference: f.ProviderPreference, Model: f.Model, Models: f.Models,
		WorktreeWrite: f.WorktreeWrite, WorktreeCommands: f.WorktreeCommands, Status: domain.AgentStatus(f.Status),
	}
	if a.Status == "" {
		a.Status = domain.AgentActive
	}
	for _, c := range f.RequestedCapabilities {
		a.RequestedCapabilities = append(a.RequestedCapabilities, domain.Capability(c))
	}
	if err := a.Validate(); err != nil {
		return domain.Agent{}, err
	}
	return a, nil
}

// Encode renders a valid Agent as its file, without timestamps. Parse(Encode(a)) has a's content
// hash.
func Encode(a domain.Agent) ([]byte, error) {
	if err := a.Validate(); err != nil {
		return nil, err
	}
	f := file{
		SchemaVersion: SchemaVersion, ID: a.ID, Name: a.Name, Role: a.Role, Instructions: a.Instructions,
		ProviderPreference: a.ProviderPreference, Model: a.Model, Models: a.Models,
		WorktreeWrite: a.WorktreeWrite, WorktreeCommands: a.WorktreeCommands, Status: string(a.Status),
	}
	for _, c := range a.RequestedCapabilities {
		f.RequestedCapabilities = append(f.RequestedCapabilities, string(c))
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(f); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	if buf.Len() > MaxBytes {
		return nil, fmt.Errorf("%w: definition is larger than %d bytes", ErrFormat, MaxBytes)
	}
	return buf.Bytes(), nil
}

// refuseAliases rejects anchors and aliases, as workflowdef does: a reviewed value must not hide
// behind a reference, and expanding references is how a small file becomes a large one.
func refuseAliases(data []byte) error {
	var root yaml.Node
	if err := yaml.NewDecoder(bytes.NewReader(data)).Decode(&root); err != nil {
		return nil // empty or malformed input is reported by the strict decode that follows
	}
	var walk func(n *yaml.Node) error
	walk = func(n *yaml.Node) error {
		if n.Kind == yaml.AliasNode || n.Anchor != "" {
			return fmt.Errorf("%w: line %d: anchors and aliases are not allowed", ErrFormat, n.Line)
		}
		for _, c := range n.Content {
			if err := walk(c); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(&root)
}
