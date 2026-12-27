//! JSON documents against the embedded JSON Schemas.

use crate::{Document, Error, Problems, broken, report};
use jsonschema::{Registry, ValidationError, Validator, error::ValidationErrorKind};
use serde::de::DeserializeOwned;
use serde_json::{Value, json};
use std::collections::BTreeMap;

const SOURCES: &[&str] = include!(concat!(env!("OUT_DIR"), "/schemas.rs"));
const BASE: &str = "https://amaru.invalid/contracts/v1/schemas/";

/// Every schema, ready to use. Making one compiles all of them, so make one and
/// share it.
#[derive(Debug)]
pub struct Schemas(BTreeMap<String, Validator>);

impl Schemas {
    pub fn new() -> Result<Self, Error> {
        let mut documents = Vec::new();
        for source in SOURCES {
            let document: Value = serde_json::from_str(source).map_err(broken)?;
            let id = document["$id"].as_str().unwrap_or_default().to_owned();
            documents.push((id, document));
        }
        let ids: Vec<String> = documents.iter().map(|(id, _)| id.clone()).collect();
        let registry = Registry::new().extend(documents).map_err(broken)?;
        let registry = registry.prepare().map_err(broken)?;
        let mut all = BTreeMap::new();
        for id in ids {
            let validator = jsonschema::options()
                .with_registry(&registry)
                .should_validate_formats(true)
                .build(&json!({ "$ref": id }))
                .map_err(broken)?;
            let name = id.strip_prefix(BASE).ok_or_else(|| broken(&id))?;
            all.insert(name.to_owned(), validator);
        }
        Ok(Self(all))
    }

    /// The names of the schemas, such as `runtime/Health.json`.
    pub fn names(&self) -> impl Iterator<Item = &str> {
        self.0.keys().map(String::as_str)
    }

    /// Check `document` against the schema `name`, and what that schema cannot
    /// say.
    pub fn check(&self, name: &str, document: &Value) -> Result<Problems, Error> {
        let validator = self.0.get(name);
        let validator = validator.ok_or_else(|| Error::Unknown(format!("schema {name}")))?;
        let mut problems = Problems::new();
        for error in validator.iter_errors(document) {
            collect(&error, &mut problems);
        }
        if problems.is_empty() && name == "ExecutionResultReport.json" {
            report::check(document, &mut problems);
        }
        Ok(problems)
    }

    /// Check `document` against the schema of `T`, and read it into `T`.
    pub fn read<T: Document + DeserializeOwned>(&self, document: Value) -> Result<T, Error> {
        let problems = self.check(T::SCHEMA, &document)?;
        if !problems.is_empty() {
            return Err(Error::Invalid(problems));
        }
        serde_json::from_value(document).map_err(|e| Error::Decode(e.to_string()))
    }
}

/// Keywords that combine schemas. Validators name their failures differently, so
/// each one has the id `condition`.
const CONDITIONS: [&str; 7] = ["allOf", "anyOf", "oneOf", "not", "if", "then", "else"];

fn collect(error: &ValidationError<'_>, problems: &mut Problems) {
    let path = error.instance_path().to_string();
    let evaluation = error.evaluation_path().to_string();
    let keyword = match error.kind().keyword() {
        // Its last part is the property that needs the missing one.
        "required"
            if evaluation
                .rsplit('/')
                .take(2)
                .any(|w| w == "dependentRequired") =>
        {
            "dependentRequired"
        }
        keyword => keyword,
    };
    let keyword = if CONDITIONS.contains(&keyword) {
        "condition"
    } else {
        keyword
    };
    let place = if path.is_empty() { "/" } else { &path };
    problems.insert(format!("{keyword}@{place}"));
    conditions(&evaluation, &path, problems);
    if let ValidationErrorKind::AnyOf { context } | ValidationErrorKind::OneOfNotValid { context } =
        error.kind()
    {
        for inner in context.iter().flatten() {
            collect(inner, problems);
        }
    }
}

/// A failure inside `allOf`, `then` or `else` is also one of the condition,
/// at the place that the condition is about. `evaluation` is the way through the
/// schemas to the failure at `path`.
fn conditions(evaluation: &str, path: &str, problems: &mut Problems) {
    let mut place = path.match_indices('/').map(|(i, _)| i).chain([path.len()]);
    let mut here = place.next().unwrap_or_default();
    let mut words = evaluation.split('/').skip(1);
    while let Some(word) = words.next() {
        match word {
            "allOf" | "then" | "else" => {
                let place = path.get(..here).filter(|p| !p.is_empty());
                problems.insert(format!("condition@{}", place.unwrap_or("/")));
                if word == "allOf" {
                    words.next();
                }
            }
            "anyOf" | "oneOf" | "$defs" => {
                words.next();
            }
            // These go one step down in the document too.
            "properties" | "patternProperties" | "prefixItems" => {
                words.next();
                here = place.next().unwrap_or(path.len());
            }
            "items" | "additionalProperties" | "unevaluatedProperties" | "contains" => {
                here = place.next().unwrap_or(path.len());
            }
            _ => {}
        }
    }
}
