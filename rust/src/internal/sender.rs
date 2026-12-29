use std::time::Duration;

use reqwest::blocking::Client;
use serde::Deserialize;

use super::failure::{FieldError, ResponseError};

pub(crate) struct Sender {
    client: Client,
    endpoint: String,
}

#[derive(Debug, Deserialize)]
struct ErrorEnvelope {
    error: Option<ErrorBody>,
}

#[derive(Debug, Deserialize)]
struct ErrorBody {
    code: Option<String>,
    message: Option<String>,
    fields: Option<Vec<FieldErrorBody>>,
}

#[derive(Debug, Deserialize)]
struct FieldErrorBody {
    field: String,
    code: String,
    message: String,
}

impl Sender {
    pub(crate) fn new(endpoint: String, timeout: Duration) -> Result<Self, reqwest::Error> {
        Ok(Self {
            client: Client::builder().timeout(timeout).build()?,
            endpoint,
        })
    }

    pub(crate) fn send(&self, payload: &str) -> Result<(), SendError> {
        let response = self
            .client
            .post(&self.endpoint)
            .header("Accept", "application/json")
            .header("Content-Type", "application/json")
            .body(payload.to_owned())
            .send()
            .map_err(SendError::Transport)?;
        let status = response.status();
        if status.is_success() {
            return Ok(());
        }
        let retry_after = parse_retry_after(
            response
                .headers()
                .get("retry-after")
                .and_then(|value| value.to_str().ok()),
        );
        let envelope = response
            .json::<ErrorEnvelope>()
            .ok()
            .and_then(|body| body.error);
        let fields = envelope
            .as_ref()
            .and_then(|body| body.fields.as_ref())
            .map(|items| items.iter().map(to_field_error).collect())
            .unwrap_or_default();
        let code = envelope
            .as_ref()
            .and_then(|body| body.code.clone())
            .unwrap_or_default();
        let message = envelope.and_then(|body| body.message).unwrap_or_default();
        Err(SendError::Response(ResponseError {
            status_code: status.as_u16(),
            code,
            message,
            fields,
            retry_after,
        }))
    }
}

#[derive(Debug, thiserror::Error)]
pub(crate) enum SendError {
    #[error("send publication request: {0}")]
    Transport(reqwest::Error),
    #[error(transparent)]
    Response(ResponseError),
}

fn to_field_error(field: &FieldErrorBody) -> FieldError {
    FieldError {
        field: field.field.clone(),
        code: field.code.clone(),
        message: field.message.clone(),
    }
}

fn parse_retry_after(value: Option<&str>) -> Option<Duration> {
    let seconds = value?.parse::<u64>().ok()?;
    Some(Duration::from_secs(seconds))
}
