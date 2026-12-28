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
pub struct Schemas {
    validators: BTreeMap<String, Validator>,
    /// By the same names.
    texts: BTreeMap<String, Value>,
}

impl Schemas {
    pub fn new() -> Result<Self, Error> {
        let mut documents = Vec::new();
        for source in SOURCES {
            let document: Value = serde_json::from_str(source).map_err(broken)?;
            let id = document["$id"].as_str().unwrap_or_default().to_owned();
            documents.push((id, document));
        }
        let ids: Vec<String> = documents.iter().map(|(id, _)| id.clone()).collect();
        let registry = Registry::new().extend(documents.clone()).map_err(broken)?;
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
        let texts = documents
            .into_iter()
            .map(|(id, text)| (id.replace(BASE, ""), text));
        Ok(Self {
            validators: all,
            texts: texts.collect(),
        })
    }

    /// The names of the schemas, such as `runtime/Health.json`.
    pub fn names(&self) -> impl Iterator<Item = &str> {
        self.validators.keys().map(String::as_str)
    }

    /// Check `document` against the schema `name`, and what that schema cannot
    /// say.
    pub fn check(&self, name: &str, document: &Value) -> Result<Problems, Error> {
        let validator = self.validators.get(name);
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

impl Schemas {
    /// Fill in what the absent fields of `document` mean: the `default` that the
    /// schema `name` has for them. The document has to be one of that schema.
    pub fn complete(&self, name: &str, document: &mut Value) -> Result<(), Error> {
        let schema = self.texts.get(name);
        let schema = schema.ok_or_else(|| Error::Unknown(format!("schema {name}")))?;
        self.fill(name, schema, document)
    }

    fn fill(&self, name: &str, schema: &Value, value: &mut Value) -> Result<(), Error> {
        if let Some(target) = schema["$ref"].as_str() {
            // One to a part of a schema is unknown: no schema with defaults has it.
            self.complete(&beside(name, target), value)?;
        }
        let branches = schema["oneOf"].as_array().into_iter().flatten();
        let meant: Vec<_> = branches.filter(|branch| is_meant(branch, value)).collect();
        for branch in meant {
            self.fill(name, branch, value)?;
        }
        if let (Some(items), Some(values)) = (schema.get("items"), value.as_array_mut()) {
            for value in values {
                self.fill(name, items, value)?;
            }
        }
        let fields = schema["properties"].as_object().into_iter().flatten();
        let Some(object) = value.as_object_mut() else {
            return Ok(());
        };
        for (field, schema) in fields {
            if let (None, Some(default)) = (object.get(field), schema.get("default")) {
                object.insert(field.clone(), default.clone());
            }
            if let Some(value) = object.get_mut(field) {
                self.fill(name, schema, value)?;
            }
        }
        Ok(())
    }
}

/// Whether `value` is of this variant, as its constant fields say.
fn is_meant(branch: &Value, value: &Value) -> bool {
    let fields = branch["properties"].as_object().into_iter().flatten();
    let mut constants = fields.filter_map(|(field, schema)| Some((field, schema.get("const")?)));
    constants.all(|(field, constant)| value.get(field) == Some(constant))
}

/// The name of the schema that `target` in the schema `name` points at.
fn beside(name: &str, target: &str) -> String {
    let mut path: Vec<&str> = name.split('/').collect();
    path.pop();
    for part in target.split('/') {
        if part == ".." {
            path.pop();
        } else {
            path.push(part);
        }
    }
    path.join("/")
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
