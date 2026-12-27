//! The contracts of the HTTP APIs, OpenAPI 3.1 in YAML. A service compares its
//! routes and answers with its own.

pub const PLATFORM: &str = include_str!("../../openapi/openapi.yaml");
pub const RUNTIME: &str = include_str!("../../openapi/runtime.yaml");
pub const BRAIN: &str = include_str!("../../openapi/brain.yaml");
