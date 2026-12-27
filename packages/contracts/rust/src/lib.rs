//! The Amaru contracts for services in Rust.
//!
//! [`Schemas`] checks JSON documents, [`Protocols`] checks Protobuf messages,
//! and [`signature`] builds and verifies the bytes that a signature covers. All
//! schemas are embedded: nothing is read or fetched at run time.
//!
//! A problem has the id `keyword@/path/in/the/document`, the same as in the
//! shared fixtures. A document is good when no problem is found.

mod protocol;
mod report;
mod schema;
pub mod signature;
mod worker;

pub use prost_reflect::DynamicMessage;
pub use protocol::Protocols;
pub use schema::Schemas;
use std::collections::BTreeSet;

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
}

fn broken(error: impl std::fmt::Display) -> Error {
    Error::Broken(error.to_string())
}
