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

func workerMessages(t *testing.T, names ...string) map[string]protoreflect.MessageDescriptor {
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
	outDescriptors := make(map[string]protoreflect.MessageDescriptor, len(names))
	for _, name := range names {
		d, err := files.FindDescriptorByName(protoreflect.FullName(name))
		if err != nil {
			t.Fatalf("find protobuf message %s: %v", name, err)
		}
		outDescriptors[name] = d.(protoreflect.MessageDescriptor)
	}
	return outDescriptors
}

type manifest struct {
	Version int     `json:"version"`
	Entries []entry `json:"entries"`
}

type entry struct {
	File                string `json:"file"`
	Schema              string `json:"schema"`
	Kind                string `json:"kind"`
	Expect              string `json:"expect"`
	Error               string `json:"error"`
	Note                string `json:"note"`
	Source              string `json:"source"`
	AuthenticatedHostID string `json:"authenticatedHostId"`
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

// workerV2AssignmentErrors enforces required proto3 fields that define the
// v2 security boundary. Proto3 itself cannot express required scalar fields.
func timestampParts(message protoreflect.Message, fieldName string) (int64, int32, bool) {
	fd := message.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || !message.Has(fd) {
		return 0, 0, false
	}
	value := message.Get(fd).Message()
	seconds := value.Descriptor().Fields().ByName("seconds")
	nanos := value.Descriptor().Fields().ByName("nanos")
	if seconds == nil || nanos == nil {
		return 0, 0, false
	}
	return value.Get(seconds).Int(), int32(value.Get(nanos).Int()), true
}

func timestampAfter(aSeconds int64, aNanos int32, bSeconds int64, bNanos int32) bool {
	return aSeconds > bSeconds || (aSeconds == bSeconds && aNanos > bNanos)
}

func workerV2AssignmentErrors(envelope protoreflect.Message, authenticatedHostID string) map[string]bool {
	ids := map[string]bool{}
	body := envelope.Descriptor().Oneofs().ByName("body")
	if body == nil {
		return ids
	}
	selected := envelope.WhichOneof(body)
	if selected == nil || selected.Name() != "assignment" {
		return ids
	}
	assignment := envelope.Get(selected).Message()
	addString := func(message protoreflect.Message, fieldName string, prefix string) {
		fd := message.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
		if fd == nil {
			ids["required@/"+prefix+"/"+fieldName] = true
			return
		}
		if message.Get(fd).String() == "" {
			ids["required@/"+prefix+"/"+string(fd.JSONName())] = true
		}
	}
	addMessage := func(message protoreflect.Message, fieldName string, prefix string) protoreflect.Message {
		fd := message.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
		if fd == nil || !message.Has(fd) {
			if fd != nil {
				ids["required@/"+prefix+"/"+string(fd.JSONName())] = true
			}
			return nil
		}
		return message.Get(fd).Message()
	}
	required := []string{"execution_id", "step_id", "attempt_id", "capability", "idempotency_key", "assignment_id", "configuration_snapshot_digest", "inputs_digest"}
	standalone := standaloneAuthorityErrors(assignment, authenticatedHostID, ids)
	if !standalone {
		required = append(required, "project_id", "dispatch_id")
	}
	for _, name := range required {
		addString(assignment, name, "assignment")
	}
	inputs := assignment.Descriptor().Fields().ByName("inputs_json")
	if inputs == nil || len(assignment.Get(inputs).Bytes()) == 0 {
		ids["required@/assignment/inputsJson"] = true
	}
	plan := assignment.Descriptor().Oneofs().ByName("plan_snapshot")
	if plan == nil || assignment.WhichOneof(plan) == nil {
		ids["required@/assignment/planSnapshot"] = true
	} else if assignment.Get(assignment.WhichOneof(plan)).String() == "" {
		ids["required@/assignment/planSnapshot"] = true
	}
	if deadline := assignment.Descriptor().Fields().ByName("deadline"); deadline == nil || !assignment.Has(deadline) {
		ids["required@/assignment/deadline"] = true
	}
	lease := addMessage(assignment, "lease", "assignment")
	if lease != nil {
		addString(lease, "lease_id", "assignment/lease")
		if fencing := lease.Descriptor().Fields().ByName("fencing_token"); fencing == nil || lease.Get(fencing).Uint() == 0 {
			ids["required@/assignment/lease/fencingToken"] = true
		}
		if expiry := lease.Descriptor().Fields().ByName("expires_at"); expiry == nil || !lease.Has(expiry) {
			ids["required@/assignment/lease/expiresAt"] = true
		}
	}
	if standalone {
		return ids
	}
	authorization := addMessage(assignment, "authorization", "assignment")
	if authorization != nil {
		for _, name := range []string{"assignment_id", "project_id", "dispatch_id", "execution_id", "step_id", "attempt_id", "lease_id", "capability", "authorization_context_id", "authorization_context_digest", "policy_revision", "operation", "audience_worker_id"} {
			addString(authorization, name, "assignment/authorization")
		}
		if expiry := authorization.Descriptor().Fields().ByName("expires_at"); expiry == nil || !authorization.Has(expiry) {
			ids["required@/assignment/authorization/expiresAt"] = true
		}
		if epoch := authorization.Descriptor().Fields().ByName("revocation_epoch"); epoch == nil || !authorization.Has(epoch) {
			ids["required@/assignment/authorization/revocationEpoch"] = true
		}
		if authenticatedHostID != "" {
			if audience := authorization.Descriptor().Fields().ByName("audience_worker_id"); audience != nil && authorization.Get(audience).String() != authenticatedHostID {
				ids["binding@/assignment/authorization/audienceWorkerId"] = true
			}
		}
		resourcesField := authorization.Descriptor().Fields().ByName("resources")
		if resourcesField == nil {
			ids["required@/assignment/authorization/resources"] = true
		} else {
			resources := authorization.Get(resourcesField).List()
			if resources.Len() != 1 {
				ids["cardinality@/assignment/authorization/resources"] = true
			} else {
				resource := resources.Get(0).Message()
				addString(resource, "type", "assignment/authorization/resources/0")
				addString(resource, "id", "assignment/authorization/resources/0")
			}
		}
		for _, name := range []string{"assignment_id", "project_id", "dispatch_id", "execution_id", "step_id", "attempt_id", "capability"} {
			outer := assignment.Descriptor().Fields().ByName(protoreflect.Name(name))
			inner := authorization.Descriptor().Fields().ByName(protoreflect.Name(name))
			if outer != nil && inner != nil {
				outerValue, innerValue := assignment.Get(outer).String(), authorization.Get(inner).String()
				if outerValue != "" && innerValue != "" && outerValue != innerValue {
					ids["binding@/assignment/authorization/"+string(inner.JSONName())] = true
				}
			}
		}
		if lease != nil {
			authSeconds, authNanos, authOK := timestampParts(authorization, "expires_at")
			leaseSeconds, leaseNanos, leaseOK := timestampParts(lease, "expires_at")
			if authOK && leaseOK && timestampAfter(authSeconds, authNanos, leaseSeconds, leaseNanos) {
				ids["bound@/assignment/authorization/expiresAt"] = true
			}
			outerID := lease.Descriptor().Fields().ByName("lease_id")
			innerID := authorization.Descriptor().Fields().ByName("lease_id")
			outerFence := lease.Descriptor().Fields().ByName("fencing_token")
			innerFence := authorization.Descriptor().Fields().ByName("fencing_token")
			if outerID != nil && innerID != nil {
				outerValue, innerValue := lease.Get(outerID).String(), authorization.Get(innerID).String()
				if outerValue != "" && innerValue != "" && outerValue != innerValue {
					ids["binding@/assignment/authorization/leaseId"] = true
				}
			}
			if outerFence != nil && innerFence != nil {
				outerValue, innerValue := lease.Get(outerFence).Uint(), authorization.Get(innerFence).Uint()
				if outerValue != 0 && innerValue != 0 && outerValue != innerValue {
					ids["binding@/assignment/authorization/fencingToken"] = true
				}
			}
		}
	}
	return ids
}

// outcome validates one fixture. For an invalid one it also returns the error ids.
func outcome(c *jsonschema.Compiler, workers map[string]protoreflect.MessageDescriptor, e entry) (string, map[string]bool, error) {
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
		name := strings.TrimPrefix(e.Schema, protoPrefix)
		w, ok := workers[name]
		if !ok {
			return "", nil, fmt.Errorf("no descriptor loaded for %s", name)
		}
		message := dynamicpb.NewMessage(w)
		if err := protojson.Unmarshal(b, message); err != nil {
			return "invalid", map[string]bool{"decode@/": true}, nil
		}
		ids := map[string]bool{}
		requiredFieldErrors(message, "", requiredFields, ids)
		if name == "amaru.worker.v2.Envelope" {
			for id := range workerV2AssignmentErrors(message, e.AuthenticatedHostID) {
				ids[id] = true
			}
			if envelope, ok := v.(map[string]any); ok {
				if assignment, ok := envelope["assignment"].(map[string]any); ok {
					if _, present := assignment["grantIds"]; present {
						ids["deprecated@/assignment/grantIds"] = true
					}
				}
			}
		}
		if len(ids) > 0 {
			return "invalid", ids, nil
		}
		return "valid", nil, nil
	}
	sch, err := c.Compile(idBase + e.Schema)
	if err != nil {
		return "", nil, fmt.Errorf("compile %s: %w", e.Schema, err)
	}
	err = sch.Validate(v)
	if err == nil {
		if e.Schema == "ExecutionResultReport.json" {
			if ids := reportErrors(v); len(ids) > 0 {
				return "invalid", ids, nil
			}
		}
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
	workers := workerMessages(t, protocolMessages(t)...)
	got := map[string]string{}
	for _, e := range loadManifest(t).Entries {
		t.Run(e.File, func(t *testing.T) {
			out, ids, err := outcome(c, workers, e)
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
		if _, ok := schemas["schemas/"+e.Schema]; !ok && !strings.HasPrefix(e.Schema, protoPrefix) {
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
		"PlatformSignature.json", "PlatformSigningKey.json", "PlatformTrustKeySet.json", "RuntimeTrustProjection.json", "RuntimeTrustChange.json", "RuntimeTrustRecord.json", "HostTrustRecord.json", "MachineKeyIdentity.json", "TrustRevocation.json", "AuthorizationContext.json", "RevocationEvent.json",
		"ProjectRevisionProvenance.json", "SecretReference.json", "ExecutionConfigValue.json", "WorkflowSnapshot.json", "ExecutionConfigurationSnapshot.json", "ExecutionDispatch.json", "ExecutionInputSnapshot.json", "ArtifactReadGrant.json", "ExecutionResultReport.json", "PlatformIngestionReceipt.json", "ArtifactUploadGrant.json", "ApprovalRequest.json", "ApprovalDecisionReference.json",
		"UsageReport.json", "UsageRecord.json", "StepExecution.json",
		"WorkflowGraph.json", "runtime/Info.json", "runtime/CreateProject.json", "runtime/Ticket.json", "runtime/ClaimTicket.json", "runtime/WorkflowVersion.json", "runtime/AnswerIntervention.json", "runtime/Secret.json", "runtime/CreateAgentDriver.json", "runtime/CreateMcpServer.json", "runtime/Host.json", "runtime/LocalEvent.json",
		"runtime/SignIn.json", "runtime/OperatorToken.json", "runtime/OperatorTokenList.json", "runtime/CreateOperatorToken.json", "runtime/NewOperatorToken.json",
		"brain/AdviceRequest.json", "brain/Advice.json",
		"identity/EnrollmentBundle.json", "identity/MachineChallenge.json", "identity/MachineProof.json", "identity/EnrollmentResult.json", "identity/LocalHostRecord.json",
		"events/Event.json", "events/EventList.json", "events/Frame.json", "events/ResyncRequired.json",
		"events/ApprovalEvent.json", "events/PolicyEvaluated.json", "events/GrantChanged.json", "events/UsageRecorded.json", "events/ResultRejectedStale.json",
		"provider/Message.json", "provider/Request.json", protoPrefix + "amaru.worker.v1.Envelope", protoPrefix + "amaru.worker.v2.Envelope",
		protoPrefix + "amaru.control.v1.EnrollRequest", protoPrefix + "amaru.control.v1.ConnectRequest", protoPrefix + "amaru.control.v1.ConnectResponse",
		"report/SourceEvent.json", "EvidenceExecutionSnapshot.json", "ExecutionEvidence.json",
		"artifact/OpenTransfer.json", "artifact/Transfer.json", "artifact/CompleteTransfer.json",
	} {
		if !have[s]["valid"] || !have[s]["invalid"] {
			t.Errorf("%s needs at least one valid and one invalid fixture (has %v)", s, have[s])
		}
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
