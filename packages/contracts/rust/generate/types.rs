//! Rust types from the JSON Schemas.
//!
//! A type has the shape of a document: its fields, and which of them can be
//! absent. Conditions and limits are left out, because the generator cannot
//! express them and `Schemas::check` enforces them. An unknown field is no
//! error for a type either (ADR-0132, observation class): the check finds it.

use serde_json::{Map, Value, json};
use std::{
    collections::{BTreeMap, BTreeSet},
    error::Error,
    fmt::Write,
};
use typify::{TypeSpace, TypeSpaceSettings};

const BASE: &str = "https://amaru.invalid/contracts/v1/schemas/";

/// Keywords that hold for a document of the right shape too, or not.
const CHECKS: [&str; 27] = [
    "$comment",
    "$defs",
    "$id",
    "$schema",
    "title",
    "contains",
    "default",
    "dependentRequired",
    "else",
    "exclusiveMaximum",
    "exclusiveMinimum",
    "format",
    "if",
    "maxContains",
    "maxItems",
    "maxLength",
    "maxProperties",
    "maximum",
    "minContains",
    "minItems",
    "minLength",
    "minProperties",
    "minimum",
    "not",
    "pattern",
    "then",
    "uniqueItems",
];

pub struct Generated {
    pub types: String,
    /// The body of a function from the name of a schema and a document to the
    /// document after a trip through its type.
    pub round_trip: String,
}

/// Generate a type for each of `schemas`.
pub fn generate(schemas: &[Value]) -> Result<Generated, Box<dyn Error>> {
    let mut definitions = BTreeMap::new();
    let mut names = Vec::new();
    for schema in schemas {
        let id = schema["$id"].as_str().ok_or("a schema without $id")?;
        let path = id.strip_prefix(BASE).ok_or("a schema with another $id")?;
        let name = type_name(path);
        // A part that a schema names for itself is a type of its own.
        let parts = schema["$defs"].as_object().into_iter().flatten();
        let parts = parts.map(|(part, schema)| (format!("{name}{part}"), schema));
        let mut shaper = Shaper {
            id,
            parts: Vec::new(),
            names: BTreeSet::new(),
        };
        let mut found = Vec::new();
        for (name, schema) in parts.chain([(name.clone(), schema)]) {
            let shape = shaper.shape(schema, &name)?;
            found.push((name, shape));
        }
        for (name, shape) in found.into_iter().chain(shaper.parts) {
            if definitions.insert(name.clone(), shape).is_some() {
                return Err(format!("two schemas have the type {name}").into());
            }
        }
        names.push((path.to_owned(), name));
    }
    rename_fields(&mut definitions);
    let mut space = TypeSpace::new(&TypeSpaceSettings::default());
    let mut types = Vec::new();
    for (name, shape) in definitions {
        types.push((name, serde_json::from_value(shape)?));
    }
    space.add_ref_types(types)?;
    let mut documents = String::new();
    let mut round_trip = String::from("match name {\n");
    for (path, name) in names {
        writeln!(
            documents,
            "impl crate::Document for {name} {{ const SCHEMA: &'static str = {path:?}; }}"
        )?;
        writeln!(
            round_trip,
            "{path:?} => trip::<amaru_contracts::types::{name}>(schemas, document),"
        )?;
    }
    round_trip.push_str("_ => unreachable!(\"{name}\"),\n}");
    let types = format!("{}\n{documents}", space.to_stream()?);
    Ok(Generated { types, round_trip })
}

/// The generator names the type of a field after its owner and the field. Where
/// a schema has that name, such as `ApprovalState`, the field gets another.
fn rename_fields(definitions: &mut BTreeMap<String, Value>) {
    let names: BTreeSet<String> = definitions.keys().cloned().collect();
    for (owner, schema) in definitions {
        let fields = schema.get_mut("properties").and_then(Value::as_object_mut);
        for (field, schema) in fields.into_iter().flatten() {
            let name = format!("{owner}{}", capital(field));
            if names.contains(&name) && schema.get("$ref").is_none() {
                schema["title"] = json!(format!("{name}Value"));
            }
        }
    }
}

fn capital(word: &str) -> String {
    let (first, rest) = word.split_at(1);
    first.to_uppercase() + rest
}

/// `runtime/Health.json` becomes `RuntimeHealth`.
fn type_name(path: &str) -> String {
    let path = path.trim_end_matches(".json");
    let mut parts: Vec<&str> = path.split('/').collect();
    let last = parts.pop().unwrap_or_default();
    let mut name = String::new();
    for part in parts {
        for word in part.split('-') {
            name.push_str(&capital(word));
        }
    }
    rust_case(&(name + last))
}

/// `CIState` is `CiState` in Rust.
fn rust_case(name: &str) -> String {
    let letters: Vec<char> = name.chars().collect();
    let capital = |i: usize| letters.get(i).is_none_or(char::is_ascii_uppercase);
    let letters = letters.iter().enumerate().map(|(i, letter)| {
        if i > 0 && capital(i - 1) && capital(i + 1) {
            letter.to_ascii_lowercase()
        } else {
            *letter
        }
    });
    letters.collect()
}

/// Takes the shape out of the schemas of one document.
struct Shaper<'a> {
    id: &'a str,
    /// Lists and maps that get a type of their own.
    parts: Vec<(String, Value)>,
    /// The names given to the types of fields.
    names: BTreeSet<String>,
}

impl Shaper<'_> {
    /// What `schema` says about the shape. `name` is that of its type.
    fn shape(&mut self, schema: &Value, name: &str) -> Result<Value, Box<dyn Error>> {
        let Value::Object(schema) = schema else {
            return Ok(schema.clone());
        };
        let mut out = Map::new();
        for (key, value) in schema {
            let value = match key.as_str() {
                key if CHECKS.contains(&key) => continue,
                "additionalProperties" | "unevaluatedProperties" if *value == json!(false) => {
                    continue;
                }
                "const" if value.is_i64() => {
                    out.insert("type".into(), json!("integer"));
                    continue;
                }
                "$ref" => json!(reference(value.as_str().unwrap_or_default(), self.id)?),
                "properties" => self.fields(value, schema.get("required"), name)?,
                "allOf" | "anyOf" | "oneOf" => {
                    let mut inner = self.branches(value, name, key != "allOf")?;
                    match inner.len() {
                        0 => continue,
                        // The only one left is what the schema says.
                        1 if key != "allOf" => {
                            out.extend(inner.pop().into_iter().flatten());
                            continue;
                        }
                        _ => json!(inner),
                    }
                }
                "items" | "additionalProperties" | "propertyNames" => {
                    let name = format!("{name}Item");
                    let mut shape = self.shape(value, &name)?;
                    self.named(&mut shape, &name)?;
                    shape
                }
                _ => value.clone(),
            };
            out.insert(key.clone(), value);
        }
        // An object that can have other fields keeps them. The generator
        // ignores `true`, and drops the fields.
        let object = schema.get("type") == Some(&json!("object"));
        let closed = |key| schema.get(key).is_some_and(|v| *v != json!(true));
        if object && !closed("additionalProperties") && !closed("unevaluatedProperties") {
            out.insert("additionalProperties".into(), json!({}));
        }
        Ok(Value::Object(out))
    }

    /// The generator makes no difference between an optional list that is empty
    /// and one that is absent. To an update they are "clear it" and "leave it",
    /// so such a list or map gets a named type, which can be absent.
    fn fields(
        &mut self,
        fields: &Value,
        required: Option<&Value>,
        owner: &str,
    ) -> Result<Value, Box<dyn Error>> {
        let required = required
            .and_then(Value::as_array)
            .map_or(&[][..], Vec::as_slice);
        let mut out = Map::new();
        for (field, schema) in fields.as_object().into_iter().flatten() {
            let name = format!("{owner}{}", capital(field));
            let mut shape = self.shape(schema, &name)?;
            let map = schema["type"] == "object" && schema.get("properties").is_none();
            let own = map || schema["type"] == "array";
            let shape = if own && !required.contains(&json!(field)) {
                let part = format!("{name}{}", if map { "Map" } else { "List" });
                let reference = json!({ "$ref": format!("#/definitions/{part}") });
                self.parts.push((part, shape));
                reference
            } else {
                self.named(&mut shape, &name)?;
                shape
            };
            out.insert(field.clone(), shape);
        }
        Ok(Value::Object(out))
    }

    /// Without a title the generator names a type after its field, and the
    /// variants of a union would share the type of the first.
    fn named(&mut self, shape: &mut Value, name: &str) -> Result<(), Box<dyn Error>> {
        let inline = ["enum", "properties", "oneOf", "anyOf"];
        if inline.iter().all(|key| shape.get(key).is_none()) {
            return Ok(());
        }
        if !self.names.insert(name.to_owned()) {
            return Err(format!("two fields have the type {name}").into());
        }
        shape["title"] = json!(name);
        Ok(())
    }

    /// The shapes of the schemas in `value` that are combined.
    fn branches(
        &mut self,
        value: &Value,
        name: &str,
        union: bool,
    ) -> Result<Vec<Map<String, Value>>, Box<dyn Error>> {
        let mut found = Vec::new();
        for (i, branch) in value.as_array().into_iter().flatten().enumerate() {
            // A string can be empty without a branch for it.
            if branch.get("const") == Some(&json!("")) {
                continue;
            }
            let name = if union {
                format!("{name}{}", variant(branch, i))
            } else {
                format!("{name}Part{i}")
            };
            let Value::Object(mut shape) = self.shape(branch, &name)? else {
                continue;
            };
            // One with only conditions says nothing about the shape.
            if shape.keys().all(|k| k == "description" || k == "required") {
                continue;
            }
            // The others that it is combined with say what else there is.
            if branch.get("additionalProperties").is_none() {
                shape.remove("additionalProperties");
            }
            // It tells the variants of a union apart.
            if branch.get("additionalProperties") == Some(&json!(false)) {
                shape.insert("additionalProperties".into(), json!(false));
            }
            found.push(shape);
        }
        Ok(found)
    }
}

/// What the type of a variant is called: `attempt.ended` becomes `AttemptEnded`.
fn variant(branch: &Value, i: usize) -> String {
    let fields = branch.get("properties");
    let tag = ["type", "kind", "mode"]
        .iter()
        .find_map(|tag| fields?.get(tag)?.get("const")?.as_str());
    match tag {
        Some(tag) => tag.split(['.', '_', '-']).map(capital).collect(),
        None => format!("Variant{i}"),
    }
}

/// The definition that `target` in the document `id` points at.
fn reference(target: &str, id: &str) -> Result<String, Box<dyn Error>> {
    let path = id.strip_prefix(BASE).unwrap_or(id);
    if let Some(part) = target.strip_prefix("#/$defs/") {
        return Ok(format!("#/definitions/{}{part}", type_name(path)));
    }
    if target.contains('#') {
        return Err(format!("{id}: a reference to a part of a schema, {target}").into());
    }
    let mut folder: Vec<&str> = path.split('/').collect();
    folder.pop();
    for part in target.split('/') {
        if part == ".." {
            folder.pop();
        } else {
            folder.push(part);
        }
    }
    Ok(format!("#/definitions/{}", type_name(&folder.join("/"))))
}
