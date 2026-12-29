use std::collections::BTreeMap;

use serde::{Serialize, Serializer};
use serde_json::Value;
use thiserror::Error;
use time::{format_description::well_known::Rfc3339, OffsetDateTime};

pub const PRIORITY_LOW: &str = "low";
pub const PRIORITY_NORMAL: &str = "normal";
pub const PRIORITY_HIGH: &str = "high";
pub const PRIORITY_CRITICAL: &str = "critical";

#[derive(Clone, Debug, Serialize)]
pub struct Event {
    pub key: String,
    pub variant: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub priority: Option<Priority>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub idempotency_key: Option<String>,
    #[serde(serialize_with = "serialize_timestamp")]
    pub timestamp: OffsetDateTime,
    pub data: BTreeMap<String, Value>,
}

#[derive(Clone, Debug, Serialize)]
#[serde(rename_all = "lowercase")]
pub enum Priority {
    Low,
    Normal,
    High,
    Critical,
}

#[derive(Debug, Error)]
#[error("invalid event field {field}: {message}")]
pub struct EventError {
    pub field: String,
    pub message: String,
}

pub(crate) fn validate(event: &Event) -> Result<(), EventError> {
    validate_key("key", &event.key, 50, true)?;
    validate_key("variant", &event.variant, 80, false)?;
    validate_idempotency_key(event.idempotency_key.as_deref())?;
    validate_data(&event.data)
}

fn validate_key(
    field: &str,
    value: &str,
    max_length: usize,
    lowercase: bool,
) -> Result<(), EventError> {
    let valid_start = value
        .chars()
        .next()
        .is_some_and(|character| character.is_ascii_alphanumeric());
    let valid_characters = value.chars().all(|character| {
        character.is_ascii_alphanumeric()
            || character == '_'
            || character == '-'
            || (!lowercase && character == '.')
    });
    let lowercase_ok = !lowercase
        || value
            .chars()
            .all(|character| !character.is_ascii_uppercase());
    if value.is_empty()
        || value.chars().count() > max_length
        || !valid_start
        || !valid_characters
        || !lowercase_ok
    {
        return Err(EventError {
            field: field.into(),
            message: "contains invalid characters or length".into(),
        });
    }
    Ok(())
}

fn validate_idempotency_key(value: Option<&str>) -> Result<(), EventError> {
    if value.is_some_and(|key| key.chars().count() > 128) {
        return Err(EventError {
            field: "idempotency_key".into(),
            message: "must not exceed 128 characters".into(),
        });
    }
    Ok(())
}

fn validate_data(data: &BTreeMap<String, Value>) -> Result<(), EventError> {
    if data.len() > 64 {
        return Err(EventError {
            field: "data".into(),
            message: "must not contain more than 64 keys".into(),
        });
    }
    data.iter().try_for_each(|(key, value)| {
        validate_key(&format!("data[{key:?}]"), key, 64, false)?;
        validate_value(key, value)
    })
}

fn validate_value(key: &str, value: &Value) -> Result<(), EventError> {
    let valid = match value {
        Value::String(text) => text.chars().count() <= 4096,
        Value::Number(_) | Value::Bool(_) | Value::Null => true,
        Value::Array(_) | Value::Object(_) => false,
    };
    if !valid {
        return Err(EventError {
            field: format!("data[{key:?}]"),
            message: "must be a string, number, boolean, or null".into(),
        });
    }
    Ok(())
}

fn serialize_timestamp<S>(timestamp: &OffsetDateTime, serializer: S) -> Result<S::Ok, S::Error>
where
    S: Serializer,
{
    timestamp
        .format(&Rfc3339)
        .map_err(serde::ser::Error::custom)?
        .serialize(serializer)
}

#[cfg(test)]
mod tests {
    use super::{validate, Event};
    use std::collections::BTreeMap;
    use time::OffsetDateTime;

    fn event(key: &str) -> Event {
        Event {
            key: key.into(),
            variant: "deployment_failed".into(),
            priority: None,
            idempotency_key: None,
            timestamp: OffsetDateTime::now_utc(),
            data: BTreeMap::new(),
        }
    }

    #[test]
    fn rejects_uppercase_event_keys() {
        assert!(validate(&event("Fake_CICD")).is_err());
    }

    #[test]
    fn accepts_valid_event() {
        assert!(validate(&event("fake_cicd")).is_ok());
    }
}
