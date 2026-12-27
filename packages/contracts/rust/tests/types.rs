#![allow(clippy::unwrap_used)]
//! The generated types hold every document and message that is valid.

use amaru_contracts::{Protocols, Schemas, messages::amaru::worker::v2::Envelope};
use prost_reflect::{ReflectMessage, prost::Message};
use serde_json::{Error, Value};
use std::fmt::Write;

/// `document` after a trip through the type of the schema `name`.
fn round_trip(name: &str, document: Value) -> Result<Value, Error> {
    include!(concat!(env!("OUT_DIR"), "/round_trip.rs"))
}

fn valid() -> impl Iterator<Item = (String, String, Value)> {
    let read = |path: &str| -> Value {
        serde_json::from_str(&std::fs::read_to_string(path).unwrap()).unwrap()
    };
    let manifest = read("fixtures/manifest.json");
    let entries = manifest["entries"].as_array().unwrap().clone();
    let entries = entries.into_iter().filter(|e| e["kind"] == "valid");
    entries.map(move |e| {
        let text = |field: &str| e[field].as_str().unwrap().to_owned();
        let document = read(&format!("fixtures/{}", text("file")));
        (text("file"), text("schema"), document)
    })
}

/// What a type does not tell apart: a nullable field that is absent or null, and
/// a number written as `1` or `1.0`.
fn plain(value: Value) -> Value {
    match value {
        Value::Object(fields) => {
            let fields = fields.into_iter().filter(|(_, v)| !v.is_null());
            fields.map(|(k, v)| (k, plain(v))).collect()
        }
        Value::Array(items) => items.into_iter().map(plain).collect(),
        Value::Number(n) if n.is_f64() => n.as_f64().unwrap().to_string().parse().unwrap(),
        other => other,
    }
}

#[test]
fn every_valid_document_keeps_its_content() {
    let schemas = Schemas::new().unwrap();
    let (mut wrong, mut seen) = (String::new(), 0);
    for (file, schema, document) in valid().filter(|(_, s, _)| !s.starts_with("proto:")) {
        seen += 1;
        match round_trip(&schema, document.clone()) {
            Err(e) => writeln!(wrong, "{file}: {e}").unwrap(),
            Ok(after) => {
                let problems = schemas.check(&schema, &after).unwrap();
                if !problems.is_empty() || plain(after.clone()) != plain(document.clone()) {
                    writeln!(wrong, "{file}: {problems:?}\n  {document}\n  {after}").unwrap();
                }
            }
        }
    }
    assert!(seen > 0);
    assert!(wrong.is_empty(), "\n{wrong}");
}

#[test]
fn a_checked_message_becomes_its_type() {
    let protocols = Protocols::new().unwrap();
    let mut seen = 0;
    for (file, _, document) in valid().filter(|(_, s, _)| s == "proto:amaru.worker.v2.Envelope") {
        seen += 1;
        let name = "amaru.worker.v2.Envelope";
        let message = protocols.from_json(name, &document.to_string()).unwrap();
        let typed: Envelope = message.transcode_to().unwrap();
        assert_ne!(typed.message_id, 0, "{file}");
        let mut again = prost_reflect::DynamicMessage::new(message.descriptor());
        again.transcode_from(&typed).unwrap();
        assert_eq!(again.encode_to_vec(), message.encode_to_vec(), "{file}");
    }
    assert!(seen > 0);
}
