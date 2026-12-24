package contracts_test

// Structural checks on the contract files. They need only the standard
// library and the YAML decoder: every schema parses, has a unique $id that
// matches its path, and every $ref (in schemas and in the OpenAPI document)
// points at a file that exists. Validating payloads against the schemas is the
// fixture suite (API-002), not this file.

import (
	"encoding/json"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const idBase = "https://amaru.invalid/contracts/v1/schemas/"

func loadSchemas(t *testing.T) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	err := filepath.WalkDir("schemas", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".json") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var doc map[string]any
		if err := json.Unmarshal(b, &doc); err != nil {
			t.Errorf("%s: %v", p, err)
			return nil
		}
		out[filepath.ToSlash(p)] = doc
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("no schemas found")
	}
	return out
}

func refs(v any, f func(string)) {
	switch x := v.(type) {
	case map[string]any:
		for k, c := range x {
			if s, ok := c.(string); ok && k == "$ref" {
				f(s)
			} else {
				refs(c, f)
			}
		}
	case []any:
		for _, c := range x {
			refs(c, f)
		}
	}
}

func TestSchemasHaveUniqueIDsMatchingTheirPath(t *testing.T) {
	seen := map[string]string{}
	for p, doc := range loadSchemas(t) {
		id, _ := doc["$id"].(string)
		want := idBase + strings.TrimSuffix(strings.TrimPrefix(p, "schemas/"), ".json") + ".json"
		if id != want {
			t.Errorf("%s: $id %q, want %q", p, id, want)
		}
		if prev, dup := seen[id]; dup {
			t.Errorf("%s and %s share $id %q", p, prev, id)
		}
		seen[id] = p
		if doc["$schema"] != "https://json-schema.org/draft/2020-12/schema" {
			t.Errorf("%s: $schema is %v, want Draft 2020-12", p, doc["$schema"])
		}
	}
}

func TestSchemaRefsResolveToFiles(t *testing.T) {
	schemas := loadSchemas(t)
	for p, doc := range schemas {
		refs(doc, func(ref string) {
			if strings.HasPrefix(ref, "#") {
				return
			}
			file, _, _ := strings.Cut(ref, "#")
			target := path.Join(path.Dir(p), file)
			if _, ok := schemas[target]; !ok {
				t.Errorf("%s: $ref %q points at %q, which does not exist", p, ref, target)
			}
		})
	}
}

// openAPIDocuments maps each product's document to the defaults its operations
// may rely on. The Environment Host has no HTTP API (ADR-0133).
func openAPIDocuments(t *testing.T) map[string]map[string]any {
	t.Helper()
	files, err := filepath.Glob("openapi/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]any{}
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := yaml.Unmarshal(b, &doc); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		out[filepath.Base(p)] = doc
	}
	for _, want := range []string{"openapi.yaml", "runtime.yaml", "brain.yaml"} {
		if out[want] == nil {
			t.Errorf("openapi/%s is missing", want)
		}
	}
	if len(out) != 3 {
		t.Errorf("openapi/ holds %d documents, want one per product with an HTTP API", len(out))
	}
	return out
}

func operations(doc map[string]any, f func(method, path string, op map[string]any)) {
	for p, item := range doc["paths"].(map[string]any) {
		for m, op := range item.(map[string]any) {
			switch o, ok := op.(map[string]any); {
			case !ok:
			case m == "get" || m == "put" || m == "post" || m == "delete" || m == "patch":
				f(m, p, o)
			}
		}
	}
}

func TestOpenAPIRefsResolveAndOperationsAreUnique(t *testing.T) {
	for name, doc := range openAPIDocuments(t) {
		if doc["openapi"] != "3.1.0" {
			t.Errorf("%s: openapi = %v, want 3.1.0", name, doc["openapi"])
		}
		refs(doc, func(ref string) {
			if local, ok := strings.CutPrefix(ref, "#/"); ok {
				var at any = doc
				for _, key := range strings.Split(local, "/") {
					m, _ := at.(map[string]any)
					at = m[key]
				}
				if at == nil {
					t.Errorf("%s: $ref %q does not resolve", name, ref)
				}
				return
			}
			file, _, _ := strings.Cut(ref, "#")
			if _, err := os.Stat(filepath.Join("openapi", filepath.FromSlash(file))); err != nil {
				t.Errorf("%s: $ref %q: %v", name, ref, err)
			}
		})
		ids := map[string]string{}
		operations(doc, func(m, p string, o map[string]any) {
			id, _ := o["operationId"].(string)
			if id == "" {
				t.Errorf("%s: %s %s has no operationId", name, strings.ToUpper(m), p)
				return
			}
			if prev, dup := ids[id]; dup {
				t.Errorf("%s: operationId %q on %s %s and %s", name, id, m, p, prev)
			}
			ids[id] = m + " " + p
		})
		for _, s := range doc["servers"].([]any) {
			u, _ := url.Parse(strings.NewReplacer("{port}", "0").Replace(s.(map[string]any)["url"].(string)))
			if !strings.HasPrefix(u.Path, "/v1") {
				t.Errorf("%s: server URL %v is not under /v1", name, u)
			}
		}
	}
}

// ADR-0133: every operation says who may call it, how stable it is and which
// milestone serves it. A document may set a default for all its operations.
func TestOperationsAreClassified(t *testing.T) {
	allowed := map[string]*regexp.Regexp{
		"x-audience":  regexp.MustCompile(`^(anyone|operator|user|machine|service)$`),
		"x-stability": regexp.MustCompile(`^(experimental|stable|deprecated)$`),
		"x-milestone": regexp.MustCompile(`^(M|R|P|B|H)[0-9]+$`),
	}
	for name, doc := range openAPIDocuments(t) {
		operations(doc, func(m, p string, o map[string]any) {
			for key, pattern := range allowed {
				value, ok := o[key]
				if !ok {
					value = doc[key]
				}
				if text, _ := value.(string); !pattern.MatchString(text) {
					t.Errorf("%s: %s %s: %s is %v", name, strings.ToUpper(m), p, key, value)
				}
			}
		})
	}
}

// ADR-0121 and ADR-0133: Brain advises. Its API has no operation that could
// start, approve or change work, whatever such an operation were called.
func TestBrainOnlyAdvises(t *testing.T) {
	got := map[string]bool{}
	operations(openAPIDocuments(t)["brain.yaml"], func(m, p string, _ map[string]any) { got[m+" "+p] = true })
	if len(got) != 2 || !got["get /health"] || !got["post /advice"] {
		t.Errorf("Brain operations are %v, want only get /health and post /advice", got)
	}
}

// Every schema compiles, whether or not a fixture uses it.
func TestSchemasCompile(t *testing.T) {
	c := compiler(t)
	for p, doc := range loadSchemas(t) {
		if _, err := c.Compile(doc["$id"].(string)); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}

// ADR-0047: no prototype namespace or product name remains in the contract
// files. PROVENANCE.md and the baseline image are the only exceptions.
func TestNoPrototypeNamesInContractFiles(t *testing.T) {
	banned := []string{"weave", "orkestra", "obsidian", "autoloop", "/v0"}
	for _, root := range []string{"schemas", "openapi", "proto"} {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, _ := os.ReadFile(p)
			low := strings.ToLower(string(b))
			for _, w := range banned {
				if strings.Contains(low, w) {
					t.Errorf("%s contains %q", p, w)
				}
			}
			return nil
		})
	}
}
