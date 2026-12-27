//! Protobuf messages, and what proto3 cannot say about them.

use crate::{Error, Problems, broken, worker};
use prost_reflect::{
    DescriptorPool, DynamicMessage, Kind, MessageDescriptor, ReflectMessage, Value,
};
use std::collections::BTreeMap;

const DESCRIPTORS: &[u8] = include_bytes!(concat!(env!("OUT_DIR"), "/protocols.binpb"));
const REQUIRED: &str = include_str!("../../proto/required.json");

/// The messages of the Worker and control protocols.
#[derive(Debug)]
pub struct Protocols {
    pool: DescriptorPool,
    /// The fields that must be set, by message.
    required: BTreeMap<String, Vec<String>>,
}

impl Protocols {
    pub fn new() -> Result<Self, Error> {
        let pool = DescriptorPool::decode(DESCRIPTORS).map_err(broken)?;
        let required = serde_json::from_str(REQUIRED).map_err(broken)?;
        let all = Self { pool, required };
        for (name, fields) in &all.required {
            let message = all.message(name)?;
            // A name that no message has would silently check nothing.
            for field in fields {
                if message.get_field_by_json_name(field).is_none()
                    && !message.oneofs().any(|o| o.name() == field)
                {
                    return Err(broken(format!("{name} has no field {field}")));
                }
            }
        }
        Ok(all)
    }

    /// The descriptor of a message, such as `amaru.worker.v2.Envelope`.
    pub fn message(&self, name: &str) -> Result<MessageDescriptor, Error> {
        let found = self.pool.get_message_by_name(name);
        found.ok_or_else(|| Error::Unknown(format!("message {name}")))
    }

    /// Read a binary message. Fields that this version does not know are kept,
    /// see [`Self::unknown`].
    pub fn decode(&self, name: &str, bytes: &[u8]) -> Result<DynamicMessage, Error> {
        let message = DynamicMessage::decode(self.message(name)?, bytes);
        message.map_err(|e| Error::Decode(e.to_string()))
    }

    /// Read a message in the JSON form of Protobuf. An unknown field is an error.
    pub fn from_json(&self, name: &str, text: &str) -> Result<DynamicMessage, Error> {
        let mut json = serde_json::Deserializer::from_str(text);
        let message = DynamicMessage::deserialize(self.message(name)?, &mut json);
        let message = message.map_err(|e| Error::Decode(e.to_string()))?;
        json.end().map_err(|e| Error::Decode(e.to_string()))?;
        Ok(message)
    }

    /// Check what the message must have. `host` is the Host that the session
    /// authenticated, for an Assignment that has to be meant for it.
    pub fn check(&self, message: &DynamicMessage, host: Option<&str>) -> Problems {
        let mut problems = Problems::new();
        self.required(message, "", &mut problems);
        if message.descriptor().full_name() == worker::ENVELOPE {
            worker::check(message, host, &mut problems);
        }
        problems
    }

    /// Check a message in its JSON form. `Error::Decode` when it is none.
    pub fn check_json(
        &self,
        name: &str,
        text: &str,
        host: Option<&str>,
    ) -> Result<Problems, Error> {
        let mut problems = self.check(&self.from_json(name, text)?, host);
        let document: serde_json::Value =
            serde_json::from_str(text).map_err(|e| Error::Decode(e.to_string()))?;
        // An empty list is not in the message any more, and still deprecated.
        if name == worker::ENVELOPE && document["assignment"].get("grantIds").is_some() {
            problems.insert(worker::DEPRECATED.into());
        }
        Ok(problems)
    }

    /// The fields and enum values, at any depth, that this version does not
    /// know. A message that carries authority must have none (ADR-0132): the
    /// unknown part can be a limit. For others they can be ignored.
    pub fn unknown(message: &DynamicMessage) -> Problems {
        let mut problems = Problems::new();
        unknown(message, "", &mut problems);
        problems
    }

    fn required(&self, message: &DynamicMessage, path: &str, problems: &mut Problems) {
        let descriptor = message.descriptor();
        let names = self.required.get(descriptor.full_name());
        for name in names.into_iter().flatten() {
            let set = match descriptor.oneofs().find(|o| o.name() == name) {
                Some(one) => one.fields().any(|f| message.has_field(&f)),
                None => descriptor
                    .get_field_by_json_name(name)
                    .is_some_and(|f| message.has_field(&f)),
            };
            if !set {
                problems.insert(format!("required@{path}/{name}"));
            }
        }
        for (field, value) in message.fields() {
            if let Value::Message(inner) = value {
                self.required(inner, &format!("{path}/{}", field.json_name()), problems);
            }
        }
    }
}

fn unknown(message: &DynamicMessage, path: &str, problems: &mut Problems) {
    for field in message.unknown_fields() {
        problems.insert(format!("unknown@{path}/{}", field.number()));
    }
    for (field, value) in message.fields() {
        unknown_in(
            value,
            &field.kind(),
            &format!("{path}/{}", field.json_name()),
            problems,
        );
    }
}

fn unknown_in(value: &Value, kind: &Kind, path: &str, problems: &mut Problems) {
    match value {
        Value::Message(message) => unknown(message, path, problems),
        Value::List(items) => {
            for (i, item) in items.iter().enumerate() {
                unknown_in(item, kind, &format!("{path}/{i}"), problems);
            }
        }
        Value::Map(entries) => {
            // The kind of a map is a message with a key and a value.
            let kind = kind.as_message().map(|m| m.map_entry_value_field().kind());
            for (key, item) in entries {
                let key = key.clone();
                let key = prost_reflect::Value::from(key);
                unknown_in(
                    item,
                    kind.as_ref().unwrap_or(&Kind::Bool),
                    &format!("{path}/{key}"),
                    problems,
                );
            }
        }
        Value::EnumNumber(number)
            if kind
                .as_enum()
                .is_some_and(|e| e.get_value(*number).is_none()) =>
        {
            problems.insert(format!("unknown@{path}"));
        }
        _ => {}
    }
}
