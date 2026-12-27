#![allow(clippy::unwrap_used)]
//! The bytes that a signature covers, the same as in Go and TypeScript. LK-08.

use amaru_contracts::signature::{Invalid, canonical, signing_input, verify};
use base64::{Engine as _, engine::general_purpose::URL_SAFE_NO_PAD};
use serde_json::{Value, json};

fn vectors() -> Value {
    serde_json::from_str(&std::fs::read_to_string("vectors/signatures.json").unwrap()).unwrap()
}

#[test]
fn every_vector_verifies_or_fails_as_it_says() {
    let vectors = vectors();
    let key = vectors["publicKey"].as_str().unwrap();
    let cases = vectors["cases"].as_array().unwrap();
    assert!(!cases.is_empty());
    for case in cases {
        let envelope = &case["envelope"];
        let kind = envelope["envelopeType"].as_str().unwrap();
        if let Some(input) = case["signingInputBase64url"].as_str() {
            let ours = signing_input(envelope, kind).unwrap();
            assert_eq!(URL_SAFE_NO_PAD.encode(ours), input, "{}", case["name"]);
        }
        let verified = verify(envelope, kind, key).is_ok();
        assert_eq!(case["verifies"], verified, "{}", case["name"]);
    }
}

#[test]
fn the_receiver_says_which_type_it_wants() {
    let vectors = vectors();
    let key = vectors["publicKey"].as_str().unwrap();
    let good = vectors["cases"].as_array().unwrap().iter();
    let good = good.clone().find(|c| c["verifies"] == true).unwrap();
    let error = verify(&good["envelope"], "somethingElse", key).unwrap_err();
    assert_eq!(error, Invalid::Type("somethingElse".into()));
    let kind = good["envelope"]["envelopeType"].as_str().unwrap();
    let mut other = good["envelope"].clone();
    other["signature"]["canonicalization"] = json!("none");
    let error = verify(&other, kind, key).unwrap_err();
    assert_eq!(error, Invalid::Envelope("canonicalization"));
}

/// The example of RFC 8785, section 3.2.2, and its order of keys by UTF-16
/// units: the vectors have neither numbers nor keys outside ASCII.
#[test]
fn numbers_and_keys_have_their_canonical_form() {
    let text = r#"{"numbers":[333333333.33333329,1E30,4.50,2e-3,0.000000000000000000000000001],
        "string":"\u20ac$\u000F\u000aA'\u0042\u0022\u005c\\\"\/","literals":[null,true,false]}"#;
    let expected = r#"{"literals":[null,true,false],"numbers":[333333333.3333333,1e+30,4.5,0.002,1e-27],"string":"€$\u000f\nA'B\"\\\\\"/"}"#;
    let value: Value = serde_json::from_str(text).unwrap();
    assert_eq!(
        String::from_utf8(canonical(&value).unwrap()).unwrap(),
        expected
    );
    let value = json!({ "\u{fb33}": 1, "\u{1f600}": 2, "\u{20ac}": 3 });
    let expected = "{\"\u{20ac}\":3,\"\u{1f600}\":2,\"\u{fb33}\":1}";
    assert_eq!(
        String::from_utf8(canonical(&value).unwrap()).unwrap(),
        expected
    );
}
