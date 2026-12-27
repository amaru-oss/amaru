#![allow(clippy::unwrap_used)]
//! The shared fixtures, with the same outcome and error ids as in Go and
//! TypeScript (`fixtures_test.go`, `test/fixtures.test.ts`). LK-07.

use amaru_contracts::{Error, Problems, Protocols, Schemas};
use serde_json::Value;
use std::{fmt::Write, fs, path::Path};

/// The validator of this crate says only that no item of a `contains` matches,
/// and not why each one does not.
const NO_DETAIL: [(&str, &str); 1] = [(
    "identity/v1/LocalHostRecord/invalid-active-with-revoked-key-only.json",
    "minContains@/keys",
)];

struct Validator {
    schemas: Schemas,
    protocols: Protocols,
}

impl Validator {
    fn outcome(&self, entry: &Value) -> (&'static str, Problems) {
        let file = Path::new("fixtures").join(entry["file"].as_str().unwrap());
        let text = fs::read_to_string(file).unwrap();
        let Ok(document) = serde_json::from_str::<Value>(&text) else {
            return ("malformed", Problems::new());
        };
        let schema = entry["schema"].as_str().unwrap();
        let problems = match schema.strip_prefix("proto:") {
            None => self.schemas.check(schema, &document).unwrap(),
            Some(name) => {
                let host = entry["authenticatedHostId"].as_str();
                match self.protocols.check_json(name, &text, host) {
                    Err(Error::Decode(_)) => Problems::from(["decode@/".to_owned()]),
                    checked => checked.unwrap(),
                }
            }
        };
        let outcome = if problems.is_empty() {
            "valid"
        } else {
            "invalid"
        };
        (outcome, problems)
    }
}

#[test]
fn every_fixture_has_its_declared_outcome_and_error_id() {
    let validator = Validator {
        schemas: Schemas::new().unwrap(),
        protocols: Protocols::new().unwrap(),
    };
    let manifest = fs::read_to_string("fixtures/manifest.json").unwrap();
    let manifest: Value = serde_json::from_str(&manifest).unwrap();
    let mut entries = manifest["entries"].as_array().unwrap().clone();
    assert!(!entries.is_empty());
    entries.sort_by_key(|e| e["file"].as_str().unwrap().to_owned());
    let (mut outcomes, mut wrong) = (String::new(), String::new());
    for entry in &entries {
        let file = entry["file"].as_str().unwrap();
        let (outcome, problems) = validator.outcome(entry);
        writeln!(outcomes, "{file}\t{outcome}").unwrap();
        let other = NO_DETAIL.iter().find(|(f, _)| *f == file);
        let id = other.map(|(_, id)| *id).or(entry["error"].as_str());
        if entry["expect"] != outcome || id.is_some_and(|id| !problems.contains(id)) {
            let expected = &entry["expect"];
            writeln!(
                wrong,
                "{file}: {outcome} {problems:?}, not {expected} {id:?}"
            )
            .unwrap();
        }
    }
    if let Some(out) = std::env::var_os("CONTRACTS_OUTCOMES_OUT") {
        fs::write(out, outcomes).unwrap();
    }
    assert!(wrong.is_empty(), "\n{wrong}");
}

#[test]
fn an_unknown_schema_is_an_error() {
    let schemas = Schemas::new().unwrap();
    assert!(schemas.names().any(|n| n == "runtime/Health.json"));
    let error = schemas.check("Nothing.json", &Value::Null).unwrap_err();
    assert!(matches!(error, Error::Unknown(_)));
}
