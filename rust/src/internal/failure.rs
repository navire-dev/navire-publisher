use std::time::Duration;

use thiserror::Error;

#[derive(Clone, Debug, Error)]
#[error("Navire returned HTTP {status_code} ({code}): {message}")]
pub struct ResponseError {
    pub status_code: u16,
    pub code: String,
    pub message: String,
    pub fields: Vec<FieldError>,
    pub retry_after: Option<Duration>,
}

#[derive(Clone, Debug, Error)]
#[error("{field}: {message}")]
pub struct ValidationError {
    pub field: String,
    pub message: String,
}

#[derive(Clone, Debug)]
pub struct FieldError {
    pub field: String,
    pub code: String,
    pub message: String,
}

#[derive(Debug, Error)]
pub enum PublishError {
    #[error(transparent)]
    Validation(#[from] ValidationError),
    #[error("publish event after {attempts} attempt(s): {source}")]
    Failed {
        attempts: usize,
        #[source]
        source: Box<dyn std::error::Error + Send + Sync>,
    },
    #[error(transparent)]
    Configuration(#[from] super::config::ConfigError),
}
