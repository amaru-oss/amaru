//! What JSON Schema cannot say about an execution report.

use crate::Problems;
use serde_json::Value;
use std::collections::BTreeSet;

/// Expects a document that already matches the schema.
pub fn check(document: &Value, problems: &mut Problems) {
    let payload = &document["payload"];
    let snapshot = &payload["executionSnapshot"];
    if snapshot["executionId"] != payload["executionId"] {
        problems.insert("binding@/payload/executionSnapshot/executionId".into());
    }
    let steps = list(&snapshot["steps"]);
    let events = list(&payload["sourceEvents"]);
    let known = texts(steps, "stepExecutionId");
    if known.len() < steps.len() || texts(steps, "stepId").len() < steps.len() {
        problems.insert("unique@/payload/executionSnapshot/steps".into());
    }
    if texts(events, "eventId").len() < events.len() {
        problems.insert("unique@/payload/sourceEvents".into());
    }
    let sequence = |event: &Value| event["executionSequence"].as_u64();
    if events
        .windows(2)
        .any(|pair| sequence(&pair[1]) != sequence(&pair[0]).and_then(|n| n.checked_add(1)))
    {
        problems.insert("sequence@/payload/sourceEvents".into());
    }
    for (i, event) in events.iter().enumerate() {
        let step = event["stepExecutionId"].as_str();
        if step.is_some_and(|step| !known.contains(step)) {
            problems.insert(format!("binding@/payload/sourceEvents/{i}/stepExecutionId"));
        }
    }
}

fn list(value: &Value) -> &[Value] {
    value.as_array().map_or(&[], Vec::as_slice)
}

fn texts<'a>(items: &'a [Value], field: &str) -> BTreeSet<&'a str> {
    items.iter().filter_map(|i| i[field].as_str()).collect()
}
