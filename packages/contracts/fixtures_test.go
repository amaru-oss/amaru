package contracts_test

// API-002: the shared fixture corpus (fixtures/manifest.json) validated
// against the schemas with a Draft 2020-12 validator. The TypeScript suite in
// test/ reads the same manifest; `make contracts-parity` compares the
// per-fixture outcomes of both.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

// Worker fixtures are protobuf JSON (the canonical JSON mapping of the
// message) validated against the message descriptors built from proto/ by
// `buf build`, so they follow the sources and not the committed baseline.
const protoPrefix = "proto:"

func workerMessage(t *testing.T, name string) protoreflect.MessageDescriptor {
	t.Helper()
	out := filepath.Join(t.TempDir(), "worker.binpb")
	if b, err := exec.Command("buf", "build", "-o", out).CombinedOutput(); err != nil {
		t.Fatalf("buf build: %v\n%s", err, b)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var set descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(raw, &set); err != nil {
		t.Fatal(err)
	}
	files, err := protodesc.NewFiles(&set)
	if err != nil {
		t.Fatal(err)
	}
	d, err := files.FindDescriptorByName(protoreflect.FullName(name))
	if err != nil {
		t.Fatal(err)
	}
	return d.(protoreflect.MessageDescriptor)
}

type manifest struct {
	Version int     `json:"version"`
	Entries []entry `json:"entries"`
}

type entry struct {
	File   string `json:"file"`
	Schema string `json:"schema"`
	Kind   string `json:"kind"`
	Expect string `json:"expect"`
	Error  string `json:"error"`
	Note   string `json:"note"`
	Source string `json:"source"`
}

var kindOutcome = map[string]string{
	"valid":          "valid",
	"forward-compat": "valid",
	"invalid":        "invalid",
	"malformed":      "malformed",
}

func loadManifest(t *testing.T) manifest {
	t.Helper()
	b, err := os.ReadFile("fixtures/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var m manifest
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("fixtures/manifest.json: %v", err)
	}
	if m.Version != 1 || len(m.Entries) == 0 {
		t.Fatalf("fixtures/manifest.json: version %d, %d entries", m.Version, len(m.Entries))
	}
	return m
}

// parse reads exactly one JSON document. Anything else is malformed.
func parse(b []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("data after the JSON document")
	}
	return v, nil
}

func compiler(t *testing.T) *jsonschema.Compiler {
	t.Helper()
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	for p, doc := range loadSchemas(t) {
		id, _ := doc["$id"].(string)
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		v, err := parse(b)
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		if err := c.AddResource(id, v); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
	}
	return c
}

// Error ids are "keyword@/instance/path". The two validators word composition
// failures differently (allOf, if/then, not, oneOf, anyOf), so those all
// normalize to the keyword "condition"; "$ref" and schema wrappers carry no
// information and are skipped. unevaluatedProperties is reported by this
// library as a false schema on the offending property, so it is mapped back
// to the object that has the property.
var conditionKinds = map[string]bool{"allOf": true, "anyOf": true, "oneOf": true, "not": true, "if": true, "then": true, "else": true}

// errorIDs lists every error id in a validation error tree.
func errorIDs(e *jsonschema.ValidationError, out map[string]bool) {
	name := reflect.TypeOf(e.ErrorKind).Elem().Name()
	kw := strings.ToLower(name[:1]) + name[1:]
	loc := e.InstanceLocation
	switch {
	case kw == "schema" || kw == "reference":
		kw = ""
	case kw == "falseSchema" && len(loc) > 0:
		kw, loc = "unevaluatedProperties", loc[:len(loc)-1]
	case conditionKinds[kw]:
		kw = "condition"
	}
	if kw != "" {
		out[kw+"@/"+strings.Join(loc, "/")] = true
	}
	for _, c := range e.Causes {
		errorIDs(c, out)
	}
}

// outcome validates one fixture. For an invalid one it also returns the error ids.
func outcome(c *jsonschema.Compiler, w protoreflect.MessageDescriptor, e entry) (string, map[string]bool, error) {
	b, err := os.ReadFile(filepath.Join("fixtures", filepath.FromSlash(e.File)))
	if err != nil {
		return "", nil, err
	}
	v, err := parse(b)
	if err != nil {
		return "malformed", nil, nil
	}
	if strings.HasPrefix(e.Schema, protoPrefix) {
		// The error id of a decode failure is "decode@/": the two protobuf
		// libraries do not share error vocabulary.
		if err := protojson.Unmarshal(b, dynamicpb.NewMessage(w)); err != nil {
			return "invalid", map[string]bool{"decode@/": true}, nil
		}
		return "valid", nil, nil
	}
	sch, err := c.Compile(idBase + e.Schema)
	if err != nil {
		return "", nil, fmt.Errorf("compile %s: %w", e.Schema, err)
	}
	err = sch.Validate(v)
	if err == nil {
		return "valid", nil, nil
	}
	var ve *jsonschema.ValidationError
	if !errors.As(err, &ve) {
		return "", nil, err
	}
	ids := map[string]bool{}
	errorIDs(ve, ids)
	return "invalid", ids, nil
}

func TestFixturesMatchTheirDeclaredOutcome(t *testing.T) {
	c := compiler(t)
	w := workerMessage(t, "amaru.worker.v1.Envelope")
	got := map[string]string{}
	for _, e := range loadManifest(t).Entries {
		t.Run(e.File, func(t *testing.T) {
			out, ids, err := outcome(c, w, e)
			if err != nil {
				t.Fatal(err)
			}
			got[e.File] = out
			if out != e.Expect {
				t.Errorf("outcome %s, manifest expects %s", out, e.Expect)
			}
			if e.Expect == "invalid" && out == "invalid" && !ids[e.Error] {
				t.Errorf("error id %q not reported; got %v", e.Error, sortedKeys(ids))
			}
		})
	}
	if p := os.Getenv("CONTRACTS_OUTCOMES_OUT"); p != "" {
		writeOutcomes(t, p, got)
	}
}

func writeOutcomes(t *testing.T, path string, got map[string]string) {
	t.Helper()
	files := make([]string, 0, len(got))
	for f := range got {
		files = append(files, f)
	}
	sort.Strings(files)
	var b strings.Builder
	for _, f := range files {
		fmt.Fprintf(&b, "%s\t%s\n", f, got[f])
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// The manifest and the directory must describe the same set of files, and
// every entry must be well formed.
func TestManifestIsCompleteAndConsistent(t *testing.T) {
	m := loadManifest(t)
	schemas := loadSchemas(t)
	listed := map[string]bool{}
	kinds := map[string]int{}
	for _, e := range m.Entries {
		if listed[e.File] {
			t.Errorf("%s is listed twice", e.File)
		}
		listed[e.File] = true
		kinds[e.Kind]++
		if want, ok := kindOutcome[e.Kind]; !ok || e.Expect != want {
			t.Errorf("%s: kind %q with expect %q", e.File, e.Kind, e.Expect)
		}
		if _, ok := schemas["schemas/"+e.Schema]; !ok && e.Schema != protoPrefix+"amaru.worker.v1.Envelope" {
			t.Errorf("%s: schema %q does not exist", e.File, e.Schema)
		}
		if (e.Expect == "invalid") != (e.Error != "") {
			t.Errorf("%s: an error id is required for invalid fixtures and only for them", e.File)
		}
		if e.Error != "" && !regexp.MustCompile(`^[A-Za-z]+@/[^ ]*$`).MatchString(e.Error) {
			t.Errorf("%s: error id %q is not keyword@/instance/path", e.File, e.Error)
		}
		if e.Kind != "valid" && e.Kind != "invalid" && e.Kind != "malformed" && e.Note == "" {
			t.Errorf("%s: a %s fixture needs a note", e.File, e.Kind)
		}
	}
	for _, k := range []string{"valid", "invalid", "forward-compat", "malformed"} {
		if kinds[k] == 0 {
			t.Errorf("the corpus has no %s fixture", k)
		}
	}
	err := filepath.WalkDir("fixtures", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Base(p) == "manifest.json" {
			return err
		}
		rel := filepath.ToSlash(strings.TrimPrefix(p, "fixtures"+string(filepath.Separator)))
		if !listed[rel] {
			t.Errorf("%s is not in the manifest", rel)
		}
		delete(listed, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for f := range listed {
		t.Errorf("%s is in the manifest but not on disk", f)
	}
	lower := map[string]string{}
	for _, e := range m.Entries {
		if prev, dup := lower[strings.ToLower(e.File)]; dup && prev != e.File {
			t.Errorf("%s and %s differ only by case (breaks case-insensitive checkouts)", e.File, prev)
		}
		lower[strings.ToLower(e.File)] = e.File
	}
}

// Every shape the contract carries for these areas has at least one valid and
// one invalid fixture, so a schema cannot be added without a test.
func TestEveryAreaIsCovered(t *testing.T) {
	m := loadManifest(t)
	have := map[string]map[string]bool{}
	for _, e := range m.Entries {
		if have[e.Schema] == nil {
			have[e.Schema] = map[string]bool{}
		}
		have[e.Schema][kindOutcome[e.Kind]] = true
	}
	for _, s := range []string{
		"LaunchCode.json", "BrowserSession.json", "Approval.json", "DecideApproval.json", "Principal.json", "PolicyRequest.json", "PolicyDecision.json", "Grant.json",
		"UsageReport.json", "UsageRecord.json", "StepExecution.json",
		"MachineKeyIdentity.json", "RuntimeTrustRecord.json", "HostTrustRecord.json", "TrustRevocation.json", "RuntimeTrustProjection.json", "RuntimeTrustChange.json",
		"AuthorizationContext.json", "AuthorizationRevocation.json", "AssignmentAuthorization.json", "PrincipalReference.json", "WorkflowSnapshot.json", "WorkDispatch.json", "WorkDispatchReceipt.json", "WorkflowEdge.json", "RuntimeExecutionReport.json", "PlatformIngestionReceipt.json", "ExecutionEvidence.json",
		"events/Event.json", "events/EventList.json", "events/Frame.json", "events/ResyncRequired.json",
		"events/ApprovalEvent.json", "events/PolicyEvaluated.json", "events/GrantChanged.json", "events/UsageRecorded.json", "events/ResultRejectedStale.json",
		"provider/Message.json", "provider/Request.json", protoPrefix + "amaru.worker.v1.Envelope",
	} {
		if !have[s]["valid"] || !have[s]["invalid"] {
			t.Errorf("%s needs at least one valid and one invalid fixture (has %v)", s, have[s])
		}
	}
}

// The Worker protobuf parser cannot express required message presence or
// cross-field equality. Keep the valid Assignment fixture aligned with the
// logical AssignmentAuthorization contract and reject stale/mismatched binding.
func TestAssignmentAuthorizationMatchesAssignment(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("fixtures", "worker", "v1", "Envelope", "valid-assignment.json"))
	if err != nil {
		t.Fatal(err)
	}
	var frame struct {
		Assignment struct {
			ExecutionID  string   `json:"executionId"`
			StepID       string   `json:"stepId"`
			AttemptID    string   `json:"attemptId"`
			Capability   string   `json:"capability"`
			ProjectID    string   `json:"projectId"`
			AssignmentID string   `json:"assignmentId"`
			GrantIDs     []string `json:"grantIds"`
			Lease        struct {
				LeaseID      string `json:"leaseId"`
				FencingToken string `json:"fencingToken"`
				ExpiresAt    string `json:"expiresAt"`
			} `json:"lease"`
			Authorization struct {
				AuthorizationID string         `json:"authorizationId"`
				SourceContextID string         `json:"sourceContextId"`
				RuntimeAudience string         `json:"runtimeAudience"`
				HostAudience    string         `json:"hostAudience"`
				OrganizationID  string         `json:"organizationId"`
				ProjectID       string         `json:"projectId"`
				ExecutionID     string         `json:"executionId"`
				StepExecutionID string         `json:"stepExecutionId"`
				AttemptID       string         `json:"attemptId"`
				AssignmentID    string         `json:"assignmentId"`
				LeaseID         string         `json:"leaseId"`
				FencingToken    string         `json:"fencingToken"`
				Capability      string         `json:"capability"`
				Resource        map[string]any `json:"resource"`
				IssuedAt        string         `json:"issuedAt"`
				ExpiresAt       string         `json:"expiresAt"`
			} `json:"authorization"`
		} `json:"assignment"`
	}
	if err := json.Unmarshal(b, &frame); err != nil {
		t.Fatal(err)
	}
	a := frame.Assignment
	x := a.Authorization
	for name, value := range map[string]string{
		"project_id": a.ProjectID, "assignment_id": a.AssignmentID, "step_id": a.StepID,
		"authorization_id": x.AuthorizationID, "source_context_id": x.SourceContextID,
		"runtime_audience": x.RuntimeAudience, "host_audience": x.HostAudience,
		"organization_id": x.OrganizationID, "step_execution_id": x.StepExecutionID,
		"execution_id": a.ExecutionID, "attempt_id": a.AttemptID, "capability": a.Capability,
		"lease_id": a.Lease.LeaseID, "lease_fencing_token": a.Lease.FencingToken,
		"authorization_execution_id": x.ExecutionID, "authorization_attempt_id": x.AttemptID,
		"authorization_lease_id": x.LeaseID, "authorization_fencing_token": x.FencingToken,
		"authorization_capability": x.Capability,
	} {
		if value == "" || value == "map[]" {
			t.Errorf("%s must be present", name)
		}
	}
	if x.Resource["type"] != "repository" || x.Resource["name"] != "example/app" {
		t.Fatal("AssignmentAuthorization resource must match the PolicyResource fixture")
	}
	if x.ProjectID != a.ProjectID || x.AssignmentID != a.AssignmentID ||
		x.ExecutionID != a.ExecutionID || x.AttemptID != a.AttemptID ||
		x.LeaseID != a.Lease.LeaseID || x.FencingToken != a.Lease.FencingToken ||
		x.Capability != a.Capability {
		t.Fatal("AssignmentAuthorization binding differs from its containing Assignment")
	}
	if len(a.GrantIDs) != 0 {
		t.Fatal("deprecated grant_ids must not be sent to the Host")
	}
	issuedAt, err := time.Parse(time.RFC3339, x.IssuedAt)
	if err != nil {
		t.Fatalf("invalid authorization issuedAt: %v", err)
	}
	expiresAt, err := time.Parse(time.RFC3339, x.ExpiresAt)
	if err != nil {
		t.Fatalf("invalid authorization expiresAt: %v", err)
	}
	leaseExpiresAt, err := time.Parse(time.RFC3339, a.Lease.ExpiresAt)
	if err != nil {
		t.Fatalf("invalid Lease expiresAt: %v", err)
	}
	if !expiresAt.After(issuedAt) || expiresAt.After(leaseExpiresAt) {
		t.Fatal("AssignmentAuthorization expiry must follow issue time and not exceed Lease expiry")
	}
}

// JSON Schema validates each payload's shape; these cross-field checks keep
// the dispatch fixture aligned with ADR-0089's immutable snapshot bindings.
func TestWorkDispatchSnapshotBindings(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("fixtures", "api", "v1", "WorkDispatch", "valid-dispatch.json"))
	if err != nil {
		t.Fatal(err)
	}
	var d struct {
		DispatchID         string `json:"dispatchId"`
		PlatformInstanceID string `json:"platformInstanceId"`
		RuntimeAudience    string `json:"runtimeAudience"`
		OrganizationID     string `json:"organizationId"`
		ProjectID          string `json:"projectId"`
		IssuedAt           string `json:"issuedAt"`
		ExpiresAt          string `json:"expiresAt"`
		WorkPackage struct {
			ID      string `json:"id"`
			Version int    `json:"version"`
			Status  string `json:"status"`
		} `json:"workPackage"`
		WorkItem struct {
			ID         string `json:"id"`
			PackageID  string `json:"packageId"`
			WorkflowID string `json:"workflowId"`
			Version    int    `json:"version"`
			Status     string `json:"status"`
		} `json:"workItem"`
		WorkflowSnapshot struct {
			SnapshotID       string `json:"snapshotId"`
			ProjectID        string `json:"projectId"`
			WorkflowID       string `json:"workflowId"`
			WorkflowRevision int    `json:"workflowRevision"`
			DefinitionHash   string `json:"definitionHash"`
			Definition struct {
				ID       string `json:"id"`
				Status   string `json:"status"`
				Revision int    `json:"revision"`
				Hash     string `json:"hash"`
				Steps []struct {
					ID         string `json:"id"`
					Capability string `json:"capability"`
				} `json:"steps"`
				Edges []struct {
					From string `json:"from"`
					To   string `json:"to"`
				} `json:"edges"`
			} `json:"definition"`
			Source struct {
				Kind          string `json:"kind"`
				CommitSHA     string `json:"commitSha"`
				BaseCommitSHA string `json:"baseCommitSha"`
				ContentDigest  string `json:"contentDigest"`
				RepositoryPath string `json:"repositoryPath"`
				WorkflowPath   string `json:"workflowPath"`
			} `json:"source"`
		} `json:"workflowSnapshot"`
		AuthorizationContext struct {
			ContextID         string `json:"contextId"`
			PlatformInstanceID string `json:"platformInstanceId"`
			RuntimeAudience   string `json:"runtimeAudience"`
			Scope struct {
				OrganizationID string `json:"organizationId"`
				ProjectID      string `json:"projectId"`
			} `json:"scope"`
			Binding struct {
				Kind string `json:"kind"`
				ID   string `json:"id"`
			} `json:"binding"`
			ExpiresAt string `json:"expiresAt"`
			Permissions []struct {
				Capability string `json:"capability"`
			} `json:"permissions"`
		} `json:"authorizationContext"`
	}
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	if d.WorkPackage.ID == "" || d.WorkPackage.Status != "active" ||
		d.WorkItem.ID == "" || d.WorkItem.PackageID != d.WorkPackage.ID ||
		d.WorkItem.WorkflowID != d.WorkflowSnapshot.WorkflowID ||
		(d.WorkItem.Status != "todo" && d.WorkItem.Status != "in_progress") {
		t.Fatal("Work Package/Item snapshot is not dispatchable or its references do not match")
	}
	w := d.WorkflowSnapshot
	if w.ProjectID != d.ProjectID || w.WorkflowID != w.Definition.ID ||
		w.WorkflowRevision != w.Definition.Revision || w.DefinitionHash != w.Definition.Hash ||
		w.Definition.Status != "active" || len(w.Definition.Steps) == 0 {
		t.Fatal("WorkflowSnapshot identity, revision, hash or active definition does not match")
	}
	if w.Source.ContentDigest == "" || w.Source.WorkflowPath != ".amaru/workflows/"+w.WorkflowID+".yaml" ||
		strings.HasPrefix(w.Source.RepositoryPath, "/") || strings.Contains("/"+w.Source.RepositoryPath+"/", "/../") ||
		(w.Source.Kind == "local_commit" && w.Source.CommitSHA == "") ||
		(w.Source.Kind == "dirty_worktree" && (w.Source.BaseCommitSHA == "" || w.Source.CommitSHA != "")) {
		t.Fatal("WorkflowSnapshot source provenance is incomplete or misrepresented")
	}
	stepIDs := make(map[string]bool, len(w.Definition.Steps))
	indegree := make(map[string]int, len(w.Definition.Steps))
	adjacency := make(map[string][]string, len(w.Definition.Steps))
	for _, step := range w.Definition.Steps {
		if step.ID == "" || stepIDs[step.ID] {
			t.Fatalf("duplicate or empty Workflow Step ID %q", step.ID)
		}
		stepIDs[step.ID] = true
		indegree[step.ID] = 0
	}
	for _, edge := range w.Definition.Edges {
		if !stepIDs[edge.From] || !stepIDs[edge.To] {
			t.Fatalf("Workflow edge %q -> %q references an unknown Step", edge.From, edge.To)
		}
		adjacency[edge.From] = append(adjacency[edge.From], edge.To)
		indegree[edge.To]++
	}
	queue := make([]string, 0, len(stepIDs))
	for id := range stepIDs {
		if indegree[id] == 0 {
			queue = append(queue, id)
		}
	}
	visited := 0
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		visited++
		for _, next := range adjacency[id] {
			indegree[next]--
			if indegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	if visited != len(stepIDs) {
		t.Fatal("Workflow graph contains a cycle")
	}
	a := d.AuthorizationContext
	permitted := make(map[string]bool, len(a.Permissions))
	for _, permission := range a.Permissions {
		permitted[permission.Capability] = true
	}
	for _, step := range w.Definition.Steps {
		if step.Capability != "" && !permitted[step.Capability] {
			t.Fatalf("Authorization Context does not cover Workflow Capability %q", step.Capability)
		}
	}
	if a.ContextID == "" || a.PlatformInstanceID != d.PlatformInstanceID ||
		a.RuntimeAudience != d.RuntimeAudience || a.Scope.OrganizationID != d.OrganizationID ||
		a.Scope.ProjectID != d.ProjectID || a.Binding.Kind != "work_dispatch" || a.Binding.ID != d.DispatchID {
		t.Fatal("Authorization Context is not bound to this dispatch audience and scope")
	}
	issuedAt, err := time.Parse(time.RFC3339, d.IssuedAt)
	if err != nil {
		t.Fatalf("invalid WorkDispatch issuedAt: %v", err)
	}
	expiresAt, err := time.Parse(time.RFC3339, d.ExpiresAt)
	if err != nil {
		t.Fatalf("invalid WorkDispatch expiresAt: %v", err)
	}
	contextExpiresAt, err := time.Parse(time.RFC3339, a.ExpiresAt)
	if err != nil {
		t.Fatalf("invalid Authorization Context expiresAt: %v", err)
	}
	if !expiresAt.After(issuedAt) || expiresAt.After(contextExpiresAt) {
		t.Fatal("WorkDispatch validity must be positive and cannot exceed Authorization Context expiry")
	}
}

func TestWorkDispatchReceiptMatchesDispatch(t *testing.T) {
	read := func(path string, target any) {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("fixtures", "api", "v1", path))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, target); err != nil {
			t.Fatal(err)
		}
	}
	var d struct {
		DispatchID string `json:"dispatchId"`
		PlatformInstanceID string `json:"platformInstanceId"`
		RuntimeAudience string `json:"runtimeAudience"`
		OrganizationID string `json:"organizationId"`
		ProjectID string `json:"projectId"`
		WorkPackage struct { ID string `json:"id"`; Version int `json:"version"` } `json:"workPackage"`
		WorkItem struct { ID string `json:"id"`; Version int `json:"version"` } `json:"workItem"`
		WorkflowSnapshot struct { SnapshotID string `json:"snapshotId"`; DefinitionHash string `json:"definitionHash"` } `json:"workflowSnapshot"`
		AuthorizationContext struct { ContextID string `json:"contextId"` } `json:"authorizationContext"`
	}
	var r struct {
		DispatchID string `json:"dispatchId"`
		AuthorizationContextID string `json:"authorizationContextId"`
		PlatformInstanceID string `json:"platformInstanceId"`
		RuntimeAudience string `json:"runtimeAudience"`
		OrganizationID string `json:"organizationId"`
		ProjectID string `json:"projectId"`
		WorkPackageID string `json:"workPackageId"`
		WorkPackageVersion int `json:"workPackageVersion"`
		WorkItemID string `json:"workItemId"`
		WorkItemVersion int `json:"workItemVersion"`
		WorkflowSnapshotID string `json:"workflowSnapshotId"`
		WorkflowDefinitionHash string `json:"workflowDefinitionHash"`
		Outcome string `json:"outcome"`
		ExecutionID string `json:"executionId"`
	}
	read("WorkDispatch/valid-dispatch.json", &d)
	read("WorkDispatchReceipt/valid-accepted.json", &r)
	if r.Outcome != "accepted" || r.ExecutionID == "" ||
		r.DispatchID != d.DispatchID || r.AuthorizationContextID != d.AuthorizationContext.ContextID ||
		r.PlatformInstanceID != d.PlatformInstanceID || r.RuntimeAudience != d.RuntimeAudience ||
		r.OrganizationID != d.OrganizationID || r.ProjectID != d.ProjectID ||
		r.WorkPackageID != d.WorkPackage.ID || r.WorkPackageVersion != d.WorkPackage.Version ||
		r.WorkItemID != d.WorkItem.ID || r.WorkItemVersion != d.WorkItem.Version ||
		r.WorkflowSnapshotID != d.WorkflowSnapshot.SnapshotID ||
		r.WorkflowDefinitionHash != d.WorkflowSnapshot.DefinitionHash {
		t.Fatal("WorkDispatchReceipt does not acknowledge the exact dispatched snapshots and scope")
	}
}

func TestRuntimeExecutionReportBindings(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("fixtures", "api", "v1", "RuntimeExecutionReport", "valid-report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		ReportID string `json:"reportId"`
		PayloadFingerprint string `json:"payloadFingerprint"`
		ProjectID string `json:"projectId"`
		ExecutionID string `json:"executionId"`
		ReportSequence int `json:"reportSequence"`
		ExecutionSnapshot struct {
			ID string `json:"id"`
			ProjectID string `json:"projectId"`
			WorkItemID string `json:"workItemId"`
			WorkflowID string `json:"workflowId"`
			Steps []struct {
				StepExecutionID string `json:"stepExecutionId"`
				AttemptID string `json:"attemptId"`
				StepID string `json:"stepId"`
				Input json.RawMessage `json:"input"`
				Usage json.RawMessage `json:"usage"`
			} `json:"steps"`
		} `json:"executionSnapshot"`
		Work *struct {
			WorkItemID string `json:"workItemId"`
		} `json:"work"`
		Workflow *struct {
			WorkflowID string `json:"workflowId"`
		} `json:"workflow"`
		AcceptedResult *struct {
			StepExecutionID string `json:"stepExecutionId"`
			AttemptID string `json:"attemptId"`
			StepID string `json:"stepId"`
		} `json:"acceptedResult"`
		Events []struct {
			SourceEventID string `json:"sourceEventId"`
			SourceSequence int `json:"sourceSequence"`
			StepID string `json:"stepId"`
		} `json:"events"`
		Usage []struct { StepExecutionID string `json:"stepExecutionId"`; AttemptID string `json:"attemptId"` } `json:"usage"`
		ArtifactUploads []struct { StepExecutionID string `json:"stepExecutionId"`; AttemptID string `json:"attemptId"` } `json:"artifactUploads"`
		Evidence []struct { StepExecutionID string `json:"stepExecutionId"`; AttemptID string `json:"attemptId"` } `json:"evidence"`
		Completeness []struct { StepExecutionID string `json:"stepExecutionId"`; AttemptID string `json:"attemptId"` } `json:"completeness"`
	}
	if err := json.Unmarshal(b, &r); err != nil { t.Fatal(err) }
	if r.ReportID == "" || r.PayloadFingerprint == "" || r.ReportSequence < 1 ||
		r.ExecutionSnapshot.ID != r.ExecutionID || r.ExecutionSnapshot.ProjectID != r.ProjectID {
		t.Fatal("Runtime report identity does not match its immutable Execution snapshot")
	}
	stepIDs := make(map[string]bool, len(r.ExecutionSnapshot.Steps))
	attempts := make(map[string]string, len(r.ExecutionSnapshot.Steps))
	for _, step := range r.ExecutionSnapshot.Steps {
		if step.StepExecutionID == "" || step.StepID == "" || stepIDs[step.StepExecutionID] {
			t.Fatalf("missing or duplicate Step Execution identity %q", step.StepExecutionID)
		}
		if len(step.Input) != 0 || len(step.Usage) != 0 {
			t.Fatal("Runtime report snapshot must omit raw Step inputs and Platform UsageRecords")
		}
		stepIDs[step.StepExecutionID] = true
		attempts[step.StepExecutionID] = step.AttemptID
	}
	if r.Work != nil && r.Work.WorkItemID != r.ExecutionSnapshot.WorkItemID {
		t.Fatal("Work reference does not match Execution snapshot")
	}
	if r.Workflow != nil && r.Workflow.WorkflowID != r.ExecutionSnapshot.WorkflowID {
		t.Fatal("Workflow reference does not match Execution snapshot")
	}
	if r.AcceptedResult != nil {
		found := false
		for _, step := range r.ExecutionSnapshot.Steps {
			if step.StepExecutionID == r.AcceptedResult.StepExecutionID &&
				step.StepID == r.AcceptedResult.StepID && step.AttemptID == r.AcceptedResult.AttemptID {
				found = true
			}
		}
		if !found { t.Fatal("accepted-result attestation does not bind to a Step Execution snapshot") }
	}
	lastSequence := 0
	eventIDs := map[string]bool{}
	for _, event := range r.Events {
		if event.SourceSequence <= lastSequence || event.SourceEventID == "" || eventIDs[event.SourceEventID] {
			t.Fatal("Runtime Events must have unique identities and increasing per-Execution source sequence")
		}
		if event.StepID != "" {
			found := false
			for _, step := range r.ExecutionSnapshot.Steps { if step.StepID == event.StepID { found = true } }
			if !found { t.Fatalf("Event references unknown Step %q", event.StepID) }
		}
		lastSequence = event.SourceSequence
		eventIDs[event.SourceEventID] = true
	}
	checkAttempt := func(stepExecutionID, attemptID string) {
		t.Helper()
		if !stepIDs[stepExecutionID] || attempts[stepExecutionID] != attemptID {
			t.Fatalf("report capture references unknown Step Execution/attempt %q/%q", stepExecutionID, attemptID)
		}
	}
	for _, item := range r.Usage { checkAttempt(item.StepExecutionID, item.AttemptID) }
	for _, item := range r.ArtifactUploads { checkAttempt(item.StepExecutionID, item.AttemptID) }
	for _, item := range r.Evidence { checkAttempt(item.StepExecutionID, item.AttemptID) }
	for _, item := range r.Completeness { if item.StepExecutionID != "" { checkAttempt(item.StepExecutionID, item.AttemptID) } }
}

func TestPlatformIngestionReceiptMatchesRuntimeReport(t *testing.T) {
	read := func(path string, target any) {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("fixtures", "api", "v1", path))
		if err != nil { t.Fatal(err) }
		if err := json.Unmarshal(b, target); err != nil { t.Fatal(err) }
	}
	var report struct {
		ReportID string `json:"reportId"`
		PayloadFingerprint string `json:"payloadFingerprint"`
		RuntimeID string `json:"runtimeId"`
		RuntimeAudience string `json:"runtimeAudience"`
		ProjectID string `json:"projectId"`
		ExecutionID string `json:"executionId"`
		ReportSequence int `json:"reportSequence"`
		Events []struct { SourceEventID string `json:"sourceEventId"` } `json:"events"`
		ArtifactUploads []struct { UploadRef string `json:"uploadRef"` } `json:"artifactUploads"`
	}
	var receipt struct {
		ReportID string `json:"reportId"`
		PayloadFingerprint string `json:"payloadFingerprint"`
		RuntimeID string `json:"runtimeId"`
		RuntimeAudience string `json:"runtimeAudience"`
		ProjectID string `json:"projectId"`
		ExecutionID string `json:"executionId"`
		ReportSequence int `json:"reportSequence"`
		Outcome string `json:"outcome"`
		ProjectJournalCursor int `json:"projectJournalCursor"`
		EventCursors []struct { SourceEventID string `json:"sourceEventId"`; ProjectCursor int `json:"projectCursor"` } `json:"eventCursors"`
		ArtifactVersions []struct { UploadRef string `json:"uploadRef"` } `json:"artifactVersions"`
	}
	read("RuntimeExecutionReport/valid-report.json", &report)
	read("PlatformIngestionReceipt/valid-captured.json", &receipt)
	if receipt.Outcome != "captured" || receipt.ReportID != report.ReportID ||
		receipt.PayloadFingerprint != report.PayloadFingerprint || receipt.RuntimeID != report.RuntimeID ||
		receipt.RuntimeAudience != report.RuntimeAudience || receipt.ProjectID != report.ProjectID ||
		receipt.ExecutionID != report.ExecutionID || receipt.ReportSequence != report.ReportSequence ||
		receipt.ProjectJournalCursor < 0 {
		t.Fatal("Platform receipt does not identify the exact captured Runtime report")
	}
	cursors := map[string]int{}
	for _, item := range receipt.EventCursors { cursors[item.SourceEventID] = item.ProjectCursor }
	for _, event := range report.Events {
		if cursors[event.SourceEventID] == 0 { t.Fatalf("receipt lacks Project cursor for source Event %q", event.SourceEventID) }
	}
	artifactRefs := map[string]bool{}
	for _, item := range receipt.ArtifactVersions { artifactRefs[item.UploadRef] = true }
	for _, artifact := range report.ArtifactUploads {
		if !artifactRefs[artifact.UploadRef] { t.Fatalf("receipt lacks verified Artifact version for upload %q", artifact.UploadRef) }
	}
}

func TestExecutionEvidenceCarriesRuntimeAndProjectProvenance(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("fixtures", "api", "v1", "ExecutionEvidence", "valid-runtime-captured-snapshot.json"))
	if err != nil { t.Fatal(err) }
	var e struct {
		Metadata struct {
			ProjectJournalCursor int `json:"projectJournalCursor"`
			RuntimeReports []struct {
				ReportID string `json:"reportId"`
				RuntimeID string `json:"runtimeId"`
				ReportSequence int `json:"reportSequence"`
				PayloadFingerprint string `json:"payloadFingerprint"`
			} `json:"runtimeReports"`
			Steps []struct { StepExecutionID string `json:"stepExecutionId"`; AttemptID string `json:"attemptId"` } `json:"steps"`
			Events []struct { Seq int `json:"seq"`; SourceEventID string `json:"sourceEventId"` } `json:"events"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal(b, &e); err != nil { t.Fatal(err) }
	if e.Metadata.ProjectJournalCursor != 42 || len(e.Metadata.RuntimeReports) != 1 ||
		e.Metadata.RuntimeReports[0].ReportID == "" || e.Metadata.RuntimeReports[0].RuntimeID == "" ||
		e.Metadata.RuntimeReports[0].ReportSequence != 1 || e.Metadata.RuntimeReports[0].PayloadFingerprint == "" {
		t.Fatal("Evidence metadata is missing Runtime report provenance or Project cursor")
	}
	if len(e.Metadata.Steps) != 1 || e.Metadata.Steps[0].StepExecutionID == "" ||
		e.Metadata.Steps[0].AttemptID == "" || len(e.Metadata.Events) != 1 ||
		e.Metadata.Events[0].Seq != 1 || e.Metadata.Events[0].SourceEventID == "" {
		t.Fatal("Evidence Step/Event attribution is incomplete")
	}
}

// Fixtures are shared by every consumer, so they must carry no secret values
// and none of the prototype's names.
func TestFixturesHaveNoSecretsOrPrototypeNames(t *testing.T) {
	secret := regexp.MustCompile(`(?i)-----BEGIN [A-Z ]*PRIVATE KEY-----|ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|sk-[A-Za-z0-9]{20,}|AKIA[0-9A-Z]{16}|xox[abpr]-[A-Za-z0-9-]{10,}|eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.|(password|passwd|secret|token|apikey|api_key)["']?\s*[:=]\s*["'][^"'\s]{8,}`)
	banned := []string{"weave", "orkestra", "obsidian", "/v0"}
	_ = filepath.WalkDir("fixtures", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, _ := os.ReadFile(p)
		if m := secret.Find(scanFixture(p, b)); m != nil {
			t.Errorf("%s looks like it contains a secret value", p)
		}
		low := strings.ToLower(string(b) + p)
		for _, w := range banned {
			if strings.Contains(low, w) {
				t.Errorf("%s contains %q", p, w)
			}
		}
		return nil
	})
}

// Only the declared all-zero, public test vector is exempt from the token-key
// heuristic. Other fields and every other value still undergo secret scanning.
func scanFixture(path string, b []byte) []byte {
	if !strings.HasPrefix(filepath.ToSlash(path), "fixtures/api/v1/BrowserSession/") {
		return b
	}
	return bytes.ReplaceAll(b, []byte(`"csrfToken": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"`), []byte(`"csrfToken": "fake"`))
}
func TestAuthFixtureExemptionIsExact(t *testing.T) {
	fake := []byte(`{"csrfToken": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", "secret": "still-detected"}`)
	got := scanFixture("fixtures/api/v1/BrowserSession/valid.json", fake)
	if bytes.Equal(fake, got) || !bytes.Contains(got, []byte(`"secret": "still-detected"`)) {
		t.Fatal("fixture scanner exemption is not narrowly scoped")
	}
	other := []byte(`{"csrfToken": "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBA"}`)
	if !bytes.Equal(scanFixture("fixtures/api/v1/BrowserSession/valid.json", other), other) || !bytes.Equal(scanFixture("fixtures/api/v1/Other/valid.json", fake), fake) {
		t.Fatal("scanner masked an undeclared token")
	}
}
