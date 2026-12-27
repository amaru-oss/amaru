//! The Amaru contracts for services in Rust.
//!
//! [`Schemas`] checks JSON documents, [`Protocols`] checks Protobuf messages,
//! and [`signature`] builds and verifies the bytes that a signature covers. All
//! schemas are embedded: nothing is read or fetched at run time.
//!
//! A problem has the id `keyword@/path/in/the/document`, the same as in the
//! shared fixtures. A document is good when no problem is found.

pub mod openapi;
mod protocol;
mod report;
mod schema;
pub mod signature;
mod worker;

/// A type for each JSON Schema: `runtime/Health.json` is `RuntimeHealth`.
///
/// Reading a document into a type proves its shape and nothing more.
/// [`Schemas::read`] checks it first.
#[allow(clippy::all, clippy::unwrap_used, missing_docs, reason = "generated")]
pub mod types {
    include!(concat!(env!("OUT_DIR"), "/types.rs"));
}

/// A type for each Protobuf message, such as `amaru::worker::v2::Envelope`.
///
/// These types drop what they do not know. Read a message with
/// [`Protocols::decode`], check it, and then turn it into its type with
/// [`DynamicMessage::transcode_to`].
#[allow(clippy::all, missing_docs, reason = "generated")]
pub mod messages {
    include!(concat!(env!("OUT_DIR"), "/messages.rs"));
}

pub use prost_reflect::DynamicMessage;
pub use protocol::Protocols;
pub use schema::Schemas;
use std::collections::BTreeSet;

/// A type with a JSON Schema of its own.
pub trait Document {
    /// The name of the schema, such as `runtime/Health.json`.
    const SCHEMA: &'static str;
}

/// What is wrong with a document, by id.
pub type Problems = BTreeSet<String>;

/// Why something could not be checked at all.
#[derive(Debug, thiserror::Error)]
pub enum Error {
    #[error("the contracts have no {0}")]
    Unknown(String),
    #[error("an embedded contract is broken: {0}")]
    Broken(String),
    #[error("not a message of this type: {0}")]
    Decode(String),
    #[error("not a valid document: {0:?}")]
    Invalid(Problems),
}

fn broken(error: impl std::fmt::Display) -> Error {
    Error::Broken(error.to_string())
}
