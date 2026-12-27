//! The bytes that an Amaru signature covers (ADR-0134), and whether a signature
//! is good. It does not say whether the key may sign, or whether the envelope is
//! still valid.

use base64::{Engine as _, engine::general_purpose::URL_SAFE_NO_PAD};
use ed25519_dalek::{Signature, VerifyingKey};
use serde_json::Value;

const DOMAIN: &str = "amaru-signature-v1";
const CANONICALIZATION: &str = "RFC8785";

#[derive(Debug, PartialEq, Eq, thiserror::Error)]
pub enum Invalid {
    #[error("the envelope has no usable {0}")]
    Envelope(&'static str),
    #[error("the envelope is not a {0}")]
    Type(String),
    #[error("not an Ed25519 public key")]
    Key,
    #[error("the signature does not match")]
    Signature,
}

/// The canonical form of a JSON value (RFC 8785).
pub fn canonical(value: &Value) -> Result<Vec<u8>, Invalid> {
    serde_json_canonicalizer::to_vec(value).map_err(|_| Invalid::Envelope("payload"))
}

/// The bytes that the signature of `envelope` covers. `expected` is the type
/// that the receiver wants: it never comes from the sender.
pub fn signing_input(envelope: &Value, expected: &str) -> Result<Vec<u8>, Invalid> {
    if envelope["envelopeType"] != expected {
        return Err(Invalid::Type(expected.to_owned()));
    }
    let signature = &envelope["signature"];
    if signature["canonicalization"] != CANONICALIZATION {
        return Err(Invalid::Envelope("canonicalization"));
    }
    let version = envelope["schemaVersion"].as_u64();
    let version = version.ok_or(Invalid::Envelope("schemaVersion"))?;
    let key = signature["keyId"].as_str();
    let key = key.ok_or(Invalid::Envelope("keyId"))?;
    // A line break would move one part into the next.
    if key.contains('\n') || expected.contains('\n') {
        return Err(Invalid::Envelope("keyId"));
    }
    let payload = envelope
        .get("payload")
        .ok_or(Invalid::Envelope("payload"))?;
    let header = format!("{DOMAIN}\n{expected}\n{version}\n{CANONICALIZATION}\n{key}\n");
    Ok([header.into_bytes(), canonical(payload)?].concat())
}

/// Verify the signature of `envelope`, which has to be of the type `expected`,
/// with a public key in base64url.
pub fn verify(envelope: &Value, expected: &str, public_key: &str) -> Result<(), Invalid> {
    let input = signing_input(envelope, expected)?;
    let key = URL_SAFE_NO_PAD.decode(public_key).ok();
    let key = key.and_then(|k| VerifyingKey::try_from(k.as_slice()).ok());
    let value = envelope["signature"]["value"].as_str();
    let value = value.and_then(|v| URL_SAFE_NO_PAD.decode(v).ok());
    let signature = value.and_then(|v| Signature::from_slice(&v).ok());
    let signature = signature.ok_or(Invalid::Signature)?;
    key.ok_or(Invalid::Key)?
        .verify_strict(&input, &signature)
        .map_err(|_| Invalid::Signature)
}
