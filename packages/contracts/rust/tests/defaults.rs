#![allow(clippy::unwrap_used)]
//! What the absent fields of a document mean.

use amaru_contracts::Schemas;
use serde_json::{Value, json};
use std::fs;

fn completed(schemas: &Schemas, name: &str, mut document: Value) -> Value {
    schemas.complete(name, &mut document).unwrap();
    let problems = schemas.check(name, &document).unwrap();
    assert!(problems.is_empty(), "{problems:?} in {document}");
    document
}

#[test]
fn a_project_without_settings_has_the_defaults() {
    let schemas = Schemas::new().unwrap();
    let document = json!({ "idempotencyKey": "k", "repository": "a/b", "settings": {} });
    let project = completed(&schemas, "runtime/CreateProject.json", document);
    let settings = &project["settings"];
    for (place, expected) in [
        ("/tracker", json!({ "kind": "github" })),
        ("/baseBranch", json!("main")),
        ("/intake/skipLabels", json!(["amaru:hold", "needs-human"])),
        ("/review/reaction", json!("thumbs_up")),
        ("/pullRequestReview/maxRounds", json!(1)),
        ("/pullRequestReview/footers/approve", json!("")),
        ("/keepBlockedWorkspace", json!("7d")),
        ("/backport/labelPrefix", json!("backport/")),
    ] {
        assert_eq!(settings.pointer(place), Some(&expected), "{place}");
    }
    // Without a default it stays absent.
    assert_eq!(settings.get("defaultProfileId"), None);
}

#[test]
fn what_is_given_stays() {
    let schemas = Schemas::new().unwrap();
    let settings = json!({
        "tracker": {
            "kind": "jira",
            "url": "https://jira.example.org",
            "projectKey": "APP",
            "credentialRef": "JIRA_TOKEN"
        },
        "intake": { "skipLabels": [] },
        "deleteMergedBranches": false,
        "checks": [{ "name": "test", "run": "make test", "timeout": "20m" }]
    });
    let settings = completed(&schemas, "runtime/ProjectSettings.json", settings);
    assert_eq!(settings["intake"]["skipLabels"], json!([]));
    assert_eq!(settings["intake"]["brokenBuilds"], false);
    assert_eq!(settings["deleteMergedBranches"], false);
    // Inside a variant and an item of a list too.
    assert_eq!(settings["tracker"]["comment"], true);
    assert_eq!(settings["checks"][0]["remote"], false);
}

/// Filling in is safe for every document that the fixtures allow, and a second
/// time changes nothing.
#[test]
fn every_valid_fixture_with_defaults_stays_valid() {
    let schemas = Schemas::new().unwrap();
    let manifest = fs::read_to_string("fixtures/manifest.json").unwrap();
    let manifest: Value = serde_json::from_str(&manifest).unwrap();
    let mut changed = 0;
    for entry in manifest["entries"].as_array().unwrap() {
        let name = entry["schema"].as_str().unwrap();
        if entry["expect"] != "valid" || !name.starts_with("runtime/") {
            continue;
        }
        let file = format!("fixtures/{}", entry["file"].as_str().unwrap());
        let document: Value = serde_json::from_str(&fs::read_to_string(file).unwrap()).unwrap();
        let first = completed(&schemas, name, document.clone());
        changed += usize::from(first != document);
        assert_eq!(completed(&schemas, name, first.clone()), first, "{name}");
    }
    assert!(changed >= 3, "{changed}");
}
