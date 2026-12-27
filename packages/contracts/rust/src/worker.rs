//! An Assignment of `amaru.worker.v2`: what it needs, and what its parts must
//! say alike.

use crate::Problems;
use prost_reflect::{DynamicMessage, ReflectMessage, Value};

pub const ENVELOPE: &str = "amaru.worker.v2.Envelope";
pub const DEPRECATED: &str = "deprecated@/assignment/grantIds";

const AT: &str = "/assignment/authorization";
const AT_STANDALONE: &str = "/assignment/standaloneAuthorization";

/// The fields that an Assignment and its authorization both have.
const SHARED: [&str; 7] = [
    "assignment_id",
    "project_id",
    "dispatch_id",
    "execution_id",
    "step_id",
    "attempt_id",
    "capability",
];

/// Check the Assignment in an envelope, if there is one.
pub fn check(envelope: &DynamicMessage, host: Option<&str>, problems: &mut Problems) {
    let Some(assignment) = part(envelope, "assignment") else {
        return;
    };
    let lease = part(&assignment, "lease");
    let standalone = part(&assignment, "standalone_authorization");
    required(&assignment, lease.as_ref(), standalone.is_some(), problems);
    if assignment
        .get_field_by_name("grant_ids")
        .is_some_and(|v| v.as_list().is_some_and(|l| !l.is_empty()))
    {
        problems.insert(DEPRECATED.into());
    }
    if let Some(authority) = standalone {
        check_standalone(&assignment, lease.as_ref(), &authority, problems);
        audience(&authority, host, AT_STANDALONE, problems);
        return;
    }
    let Some(authority) = part(&assignment, "authorization") else {
        problems.insert(format!("required@{AT}"));
        return;
    };
    check_managed(&authority, problems);
    audience(&authority, host, AT, problems);
    for name in SHARED {
        same(&assignment, &authority, name, problems);
    }
    if let Some(lease) = &lease {
        same(lease, &authority, "lease_id", problems);
        same(lease, &authority, "fencing_token", problems);
        if ends_after(&authority, lease) {
            problems.insert(format!("bound@{AT}/expiresAt"));
        }
    }
}

fn required(
    assignment: &DynamicMessage,
    lease: Option<&DynamicMessage>,
    standalone: bool,
    problems: &mut Problems,
) {
    let place = "/assignment";
    let always = [
        "execution_id",
        "step_id",
        "attempt_id",
        "capability",
        "idempotency_key",
        "assignment_id",
        "configuration_snapshot_digest",
        "inputs_digest",
        "inputs_json",
        "deadline",
        "lease",
    ];
    present(assignment, &always, place, problems);
    if !standalone {
        present(assignment, &["project_id", "dispatch_id"], place, problems);
    }
    let plan = ["workflow_snapshot_digest", "input_snapshot_digest"];
    if plan.iter().all(|name| !is_set(assignment, name)) {
        problems.insert("required@/assignment/planSnapshot".into());
    }
    if let Some(lease) = lease {
        let names = ["lease_id", "fencing_token", "expires_at"];
        present(lease, &names, "/assignment/lease", problems);
    }
}

/// The authority that a Platform gave.
fn check_managed(authority: &DynamicMessage, problems: &mut Problems) {
    present(authority, &SHARED, AT, problems);
    let more = [
        "lease_id",
        "authorization_context_id",
        "authorization_context_digest",
        "policy_revision",
        "operation",
        "audience_worker_id",
        "expires_at",
    ];
    present(authority, &more, AT, problems);
    // Zero is an epoch, so only its absence counts.
    if !authority.has_field_by_name("revocation_epoch") {
        problems.insert(format!("required@{AT}/revocationEpoch"));
    }
    let resources = authority.get_field_by_name("resources");
    match resources.as_ref().and_then(|r| r.as_list()) {
        Some([Value::Message(resource)]) => {
            let place = format!("{AT}/resources/0");
            present(resource, &["type", "id"], &place, problems);
        }
        _ => {
            problems.insert(format!("cardinality@{AT}/resources"));
        }
    }
}

/// The authority of a Runtime without a Platform (ADR-0110). It must say the
/// same as the Assignment also where one of them says nothing.
fn check_standalone(
    assignment: &DynamicMessage,
    lease: Option<&DynamicMessage>,
    authority: &DynamicMessage,
    problems: &mut Problems,
) {
    for name in ["project_id", "dispatch_id"] {
        if is_set(assignment, name) {
            problems.insert(format!("mode@/assignment/{}", json_name(assignment, name)));
        }
    }
    let mut bind = |outer: &DynamicMessage, name: &str| {
        if outer.get_field_by_name(name) != authority.get_field_by_name(name) {
            let name = json_name(authority, name);
            problems.insert(format!("binding@{AT_STANDALONE}/{name}"));
        }
    };
    for name in [
        "assignment_id",
        "execution_id",
        "step_id",
        "attempt_id",
        "capability",
        "configuration_snapshot_digest",
        "idempotency_key",
    ] {
        bind(assignment, name);
    }
    if let Some(lease) = lease {
        bind(lease, "lease_id");
        bind(lease, "fencing_token");
        if ends_after(authority, lease) {
            problems.insert(format!("bound@{AT_STANDALONE}/expiresAt"));
        }
    }
}

fn audience(authority: &DynamicMessage, host: Option<&str>, at: &str, problems: &mut Problems) {
    let audience = authority.get_field_by_name("audience_worker_id");
    let audience = audience.as_ref().and_then(|a| a.as_str());
    if host.is_some_and(|host| audience != Some(host)) {
        problems.insert(format!("binding@{at}/audienceWorkerId"));
    }
}

/// `outer` and the authority have to agree on `name` when both have it. That
/// one of them does not is a problem of its own.
fn same(outer: &DynamicMessage, authority: &DynamicMessage, name: &str, problems: &mut Problems) {
    if is_set(outer, name)
        && is_set(authority, name)
        && outer.get_field_by_name(name) != authority.get_field_by_name(name)
    {
        problems.insert(format!("binding@{AT}/{}", json_name(authority, name)));
    }
}

fn present(message: &DynamicMessage, names: &[&str], at: &str, problems: &mut Problems) {
    for name in names {
        if !is_set(message, name) {
            problems.insert(format!("required@{at}/{}", json_name(message, name)));
        }
    }
}

/// Whether a field is there and not empty or zero, also one that is `optional`.
fn is_set(message: &DynamicMessage, name: &str) -> bool {
    let Some(field) = message.descriptor().get_field_by_name(name) else {
        return false;
    };
    let value = message.get_field(&field);
    message.has_field(&field)
        && (field.kind().as_message().is_some() || !value.is_default(&field.kind()))
}

fn part(message: &DynamicMessage, name: &str) -> Option<DynamicMessage> {
    let there = message.has_field_by_name(name);
    let value = message.get_field_by_name(name).filter(|_| there)?;
    value.as_message().cloned()
}

fn json_name(message: &DynamicMessage, name: &str) -> String {
    let field = message.descriptor().get_field_by_name(name);
    field.map_or_else(|| name.to_owned(), |f| f.json_name().to_owned())
}

/// Whether the authority lasts longer than the Lease.
fn ends_after(authority: &DynamicMessage, lease: &DynamicMessage) -> bool {
    let end = |message: &DynamicMessage| {
        let time = part(message, "expires_at")?;
        let seconds = time.get_field_by_name("seconds")?.as_i64()?;
        Some((seconds, time.get_field_by_name("nanos")?.as_i32()?))
    };
    matches!((end(authority), end(lease)), (Some(a), Some(l)) if a > l)
}
