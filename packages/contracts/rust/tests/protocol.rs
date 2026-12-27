#![allow(clippy::unwrap_used)]
//! Binary messages with something that this version does not know. LK-07.

use amaru_contracts::{DynamicMessage, Protocols};
use prost_reflect::{ReflectMessage, Value, prost::Message as _};

const ENVELOPE: &str = "amaru.worker.v2.Envelope";

fn assignment(protocols: &Protocols) -> DynamicMessage {
    let manifest = std::fs::read_to_string("fixtures/manifest.json").unwrap();
    let manifest: serde_json::Value = serde_json::from_str(&manifest).unwrap();
    let entries = manifest["entries"].as_array().unwrap();
    let mut texts = entries
        .iter()
        .filter(|e| e["schema"] == format!("proto:{ENVELOPE}") && e["expect"] == "valid")
        .map(|e| std::fs::read_to_string(format!("fixtures/{}", e["file"].as_str().unwrap())));
    let text = texts
        .find_map(|t| t.ok().filter(|t| t.contains("\"authorization\"")))
        .unwrap();
    protocols.from_json(ENVELOPE, &text).unwrap()
}

/// Field 9999 with the number 1, as a later version could send it.
const LATER: [u8; 4] = [0xf8, 0xf0, 0x04, 0x01];

/// `message` with `LATER` in the message at `path`.
fn with_later(message: &DynamicMessage, path: &[&str]) -> DynamicMessage {
    let Some((name, rest)) = path.split_first() else {
        let bytes = [message.encode_to_vec(), LATER.to_vec()].concat();
        return DynamicMessage::decode(message.descriptor(), bytes.as_slice()).unwrap();
    };
    let mut message = message.clone();
    match message.get_field_by_name_mut(name).unwrap() {
        Value::Message(inner) => *inner = with_later(inner, rest),
        Value::List(items) => {
            let inner = with_later(items[0].as_message().unwrap(), rest);
            items[0] = Value::Message(inner);
        }
        other => unreachable!("{other:?}"),
    }
    message
}

#[test]
fn an_unknown_field_is_found_at_any_depth() {
    let protocols = Protocols::new().unwrap();
    let good = assignment(&protocols);
    let again = protocols.decode(ENVELOPE, &good.encode_to_vec()).unwrap();
    assert!(Protocols::unknown(&again).is_empty());
    assert!(protocols.check(&again, None).is_empty());
    for (path, place) in [
        (&[][..], ""),
        (&["assignment"], "/assignment"),
        (&["assignment", "lease"], "/assignment/lease"),
        (&["assignment", "deadline"], "/assignment/deadline"),
        (
            &["assignment", "authorization", "resources"],
            "/assignment/authorization/resources/0",
        ),
    ] {
        let bytes = with_later(&good, path).encode_to_vec();
        let message = protocols.decode(ENVELOPE, &bytes).unwrap();
        let found = Protocols::unknown(&message);
        assert_eq!(
            found.into_iter().collect::<Vec<_>>(),
            [format!("unknown@{place}/9999")]
        );
    }
}

#[test]
fn an_unknown_enum_value_is_found() {
    let protocols = Protocols::new().unwrap();
    let mut hello = DynamicMessage::new(protocols.message("amaru.worker.v2.Hello").unwrap());
    hello.set_field_by_name("mode", Value::EnumNumber(99));
    let bytes = hello.encode_to_vec();
    let hello = protocols.decode("amaru.worker.v2.Hello", &bytes).unwrap();
    let found = Protocols::unknown(&hello);
    assert_eq!(found.into_iter().collect::<Vec<_>>(), ["unknown@/mode"]);
}

#[test]
fn bytes_that_are_no_message_are_an_error() {
    let protocols = Protocols::new().unwrap();
    assert!(protocols.decode(ENVELOPE, &[0xff]).is_err());
}

/// Each field that the authority shares with the Assignment or its Lease.
#[test]
fn the_authority_is_for_this_assignment_and_lease() {
    let protocols = Protocols::new().unwrap();
    let good = assignment(&protocols);
    for name in [
        "assignment_id",
        "project_id",
        "dispatch_id",
        "execution_id",
        "step_id",
        "attempt_id",
        "capability",
        "lease_id",
        "fencing_token",
    ] {
        let mut envelope = good.clone();
        let outer = envelope.get_field_by_name_mut("assignment").unwrap();
        let outer = outer.as_message_mut().unwrap();
        let authority = outer.get_field_by_name_mut("authorization").unwrap();
        let authority = authority.as_message_mut().unwrap();
        let field = authority.descriptor().get_field_by_name(name).unwrap();
        let other = match authority.get_field(&field).as_ref() {
            Value::U64(n) => Value::U64(n + 1),
            _ => Value::String("another".into()),
        };
        authority.set_field(&field, other);
        let id = format!("binding@/assignment/authorization/{}", field.json_name());
        assert_eq!(
            protocols
                .check(&envelope, None)
                .into_iter()
                .collect::<Vec<_>>(),
            [id]
        );
    }
}
