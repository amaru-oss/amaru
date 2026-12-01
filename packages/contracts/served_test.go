package contracts_test

// Served responses (#18): a client that drove a running Platform writes one JSON line per response,
// {"method","path","status","body"}, with path as the OpenAPI template. Each body must validate against the
// schema OpenAPI declares for that operation and status (or its default response). A stream frame is recorded
// as {"method","path","status":101,"frame"} and must validate against events/Frame.json. Opt-in: the
// PostgreSQL-tagged `amaru serve` test sets AMARU_CONTRACT_CAPTURES; without it the test skips.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type capture struct {
	Method string          `json:"method"`
	Path   string          `json:"path"`
	Status int             `json:"status"`
	Body   json.RawMessage `json:"body"`
	Frame  json.RawMessage `json:"frame"`
}

// responseSchema resolves the schema id OpenAPI declares for one operation and status.
func responseSchema(doc map[string]any, c capture) (string, error) {
	paths, _ := doc["paths"].(map[string]any)
	item, ok := paths[c.Path].(map[string]any)
	if !ok {
		return "", fmt.Errorf("path %s is not in OpenAPI", c.Path)
	}
	op, ok := item[strings.ToLower(c.Method)].(map[string]any)
	if !ok {
		return "", fmt.Errorf("%s %s is not in OpenAPI", c.Method, c.Path)
	}
	responses, _ := op["responses"].(map[string]any)
	response, ok := responses[strconv.Itoa(c.Status)].(map[string]any)
	if !ok {
		if response, ok = responses["default"].(map[string]any); !ok {
			return "", fmt.Errorf("%s %s declares no %d or default response", c.Method, c.Path, c.Status)
		}
	}
	if ref, _ := response["$ref"].(string); ref != "" {
		name, found := strings.CutPrefix(ref, "#/components/responses/")
		components, _ := doc["components"].(map[string]any)
		shared, _ := components["responses"].(map[string]any)
		if response, ok = shared[name].(map[string]any); !found || !ok {
			return "", fmt.Errorf("%s %s: unresolved response %s", c.Method, c.Path, ref)
		}
	}
	content, _ := response["content"].(map[string]any)
	media, _ := content["application/json"].(map[string]any)
	schema, _ := media["schema"].(map[string]any)
	ref, _ := schema["$ref"].(string)
	name, found := strings.CutPrefix(ref, "../schemas/")
	if !found || strings.Contains(name, "#") {
		return "", fmt.Errorf("%s %s %d: no JSON schema reference (%q)", c.Method, c.Path, c.Status, ref)
	}
	return idBase + name, nil
}

func TestServedResponsesMatchTheContract(t *testing.T) {
	path := os.Getenv("AMARU_CONTRACT_CAPTURES")
	if path == "" {
		t.Skip("AMARU_CONTRACT_CAPTURES is not set")
	}
	b, err := os.ReadFile("openapi/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	c := compiler(t)
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 4<<20)
	n, frames := 0, 0
	for scanner.Scan() {
		n++
		var got capture
		if err := json.Unmarshal(scanner.Bytes(), &got); err != nil {
			t.Fatalf("capture %d: %v", n, err)
		}
		id, err := responseSchema(doc, got)
		if got.Frame != nil {
			frames++
			id, err = frameSchema(doc, got)
			got.Body = got.Frame
		}
		if err != nil {
			t.Errorf("capture %d: %v", n, err)
			continue
		}
		sch, err := c.Compile(id)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		body, err := parse(got.Body)
		if err != nil {
			t.Errorf("capture %d %s %s: body: %v", n, got.Method, got.Path, err)
			continue
		}
		if err := sch.Validate(body); err != nil {
			t.Errorf("capture %d %s %s %d does not match %s: %v", n, got.Method, got.Path, got.Status, id, err)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no captured responses")
	}
	t.Logf("%d served responses, %d of them stream frames, match their OpenAPI schemas", n, frames)
}

// frameSchema checks that a frame belongs to a documented WebSocket upgrade (a 101 response) and returns the
// Frame schema.
func frameSchema(doc map[string]any, c capture) (string, error) {
	paths, _ := doc["paths"].(map[string]any)
	item, _ := paths[c.Path].(map[string]any)
	op, _ := item[strings.ToLower(c.Method)].(map[string]any)
	responses, _ := op["responses"].(map[string]any)
	if _, ok := responses["101"]; !ok || c.Status != 101 || c.Body != nil {
		return "", fmt.Errorf("%s %s is not a documented stream", c.Method, c.Path)
	}
	return idBase + "events/Frame.json", nil
}
