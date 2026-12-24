package contracts_test

// Checks on Protobuf messages that proto3 cannot express. test/protocol.ts
// holds the same rules; both read proto/required.json.

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

var requiredFields map[string][]string

// protocolMessages loads the required-field table and lists every message that
// a fixture names.
func protocolMessages(t *testing.T) []string {
	t.Helper()
	readJSON(t, "proto/required.json", &requiredFields)
	seen := map[string]bool{}
	var out []string
	for _, e := range loadManifest(t).Entries {
		if name, ok := strings.CutPrefix(e.Schema, protoPrefix); ok && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

// requiredFieldErrors reports required fields that are absent, empty or zero,
// at any depth. An unset enum counts as absent.
func requiredFieldErrors(m protoreflect.Message, path string, table map[string][]string, ids map[string]bool) {
	d := m.Descriptor()
	for _, name := range table[string(d.FullName())] {
		if one := d.Oneofs().ByName(protoreflect.Name(name)); one != nil {
			if m.WhichOneof(one) == nil {
				ids["required@"+path+"/"+name] = true
			}
			continue
		}
		if f := d.Fields().ByJSONName(name); f == nil || !m.Has(f) {
			ids["required@"+path+"/"+name] = true
		}
	}
	m.Range(func(f protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		if f.Message() != nil && !f.IsList() && !f.IsMap() && !strings.HasPrefix(string(f.Message().FullName()), "google.protobuf.") {
			requiredFieldErrors(v.Message(), path+"/"+f.JSONName(), table, ids)
		}
		return true
	})
}

// A name in the table that no message has would silently check nothing.
func TestRequiredFieldTableMatchesTheProtocols(t *testing.T) {
	protocolMessages(t)
	names := make([]string, 0, len(requiredFields))
	for name := range requiredFields {
		names = append(names, name)
	}
	for name, d := range workerMessages(t, names...) {
		for _, field := range requiredFields[name] {
			if d.Oneofs().ByName(protoreflect.Name(field)) == nil && d.Fields().ByJSONName(field) == nil {
				t.Errorf("%s has no field %s", name, field)
			}
		}
	}
}

// standaloneAuthorityErrors checks an Assignment whose authority is the
// standalone variant (ADR-0110) and reports whether it is.
func standaloneAuthorityErrors(assignment protoreflect.Message, authenticatedHostID string, ids map[string]bool) bool {
	fields := assignment.Descriptor().Fields()
	field := fields.ByName("standalone_authorization")
	if !assignment.Has(field) {
		return false
	}
	authority := assignment.Get(field).Message()
	const at = "/assignment/standaloneAuthorization/"
	text := func(m protoreflect.Message, name string) string {
		return m.Get(m.Descriptor().Fields().ByName(protoreflect.Name(name))).String()
	}
	for _, name := range []string{"project_id", "dispatch_id"} {
		if text(assignment, name) != "" {
			ids["mode@/assignment/"+fields.ByName(protoreflect.Name(name)).JSONName()] = true
		}
	}
	bind := func(outer protoreflect.Message, name string) {
		if text(outer, name) != text(authority, name) {
			ids["binding@"+at+authority.Descriptor().Fields().ByName(protoreflect.Name(name)).JSONName()] = true
		}
	}
	for _, name := range []string{"assignment_id", "execution_id", "step_id", "attempt_id", "capability", "configuration_snapshot_digest", "idempotency_key"} {
		bind(assignment, name)
	}
	if lease := assignment.Get(fields.ByName("lease")).Message(); lease.IsValid() {
		bind(lease, "lease_id")
		bind(lease, "fencing_token")
		as, an, ok := timestampParts(authority, "expires_at")
		ls, ln, leaseOK := timestampParts(lease, "expires_at")
		if ok && leaseOK && timestampAfter(as, an, ls, ln) {
			ids["bound@"+at+"expiresAt"] = true
		}
	}
	if authenticatedHostID != "" && text(authority, "audience_worker_id") != authenticatedHostID {
		ids["binding@"+at+"audienceWorkerId"] = true
	}
	return true
}
