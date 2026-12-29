use std::time::Duration;

use thiserror::Error;
use url::Url;

pub const EVENTS_ENDPOINT_PATH: &str = "/api/v1/events";
pub const BACKOFF_EXPONENTIAL: &str = "exponential";

#[derive(Clone, Debug)]
pub struct Config {
    pub base_url: String,
    pub timeout: Duration,
    pub retry: RetryConfig,
}

impl Config {
    pub fn new(base_url: impl Into<String>) -> Self {
        Self {
            base_url: base_url.into(),
            timeout: Duration::from_secs(10),
            retry: RetryConfig::default(),
        }
    }
}

#[derive(Clone, Debug)]
pub struct RetryConfig {
    pub enabled: bool,
    pub max_attempts: usize,
    pub initial_wait: Duration,
    pub max_wait: Duration,
    pub backoff: BackoffStrategy,
}

impl Default for RetryConfig {
    fn default() -> Self {
        Self {
            enabled: false,
            max_attempts: 3,
            initial_wait: Duration::from_secs(5),
            max_wait: Duration::from_secs(30),
            backoff: BackoffStrategy::Exponential,
        }
    }
}

#[derive(Clone, Debug, Eq, PartialEq)]
pub enum BackoffStrategy {
    Exponential,
}

#[derive(Clone, Debug)]
pub(crate) struct NormalizedConfig {
    pub endpoint: String,
    pub timeout: Duration,
    pub retry: RetryConfig,
}

#[derive(Debug, Error)]
pub enum ConfigError {
    #[error("invalid publisher configuration: {0}")]
    Invalid(String),
}

pub(crate) fn normalize(config: &Config) -> Result<NormalizedConfig, ConfigError> {
    let endpoint = event_endpoint(&config.base_url)?;
    validate_timeout(config.timeout)?;
    let retry = normalize_retry(&config.retry)?;
    Ok(NormalizedConfig {
        endpoint,
        timeout: config.timeout,
        retry,
    })
}

fn event_endpoint(base_url: &str) -> Result<String, ConfigError> {
    let mut url =
        Url::parse(base_url).map_err(|error| ConfigError::Invalid(format!("base URL: {error}")))?;
    validate_url(&url)?;
    url.set_path(&format!(
        "{}{}",
        url.path().trim_end_matches('/'),
        EVENTS_ENDPOINT_PATH
    ));
    Ok(url.to_string())
}

fn validate_url(url: &Url) -> Result<(), ConfigError> {
    if !matches!(url.scheme(), "http" | "https") {
        return Err(ConfigError::Invalid(
            "base URL scheme must be http or https".into(),
        ));
    }
    if url.host_str().is_none() {
        return Err(ConfigError::Invalid("base URL host is required".into()));
    }
    if !url.username().is_empty() || url.password().is_some() {
        return Err(ConfigError::Invalid(
            "base URL userinfo is not allowed".into(),
        ));
    }
    if url.query().is_some() || url.fragment().is_some() {
        return Err(ConfigError::Invalid(
            "base URL query and fragment are not allowed".into(),
        ));
    }
    Ok(())
}

fn validate_timeout(timeout: Duration) -> Result<(), ConfigError> {
    if timeout.is_zero() {
        return Err(ConfigError::Invalid("timeout must be positive".into()));
    }
    Ok(())
}

fn normalize_retry(config: &RetryConfig) -> Result<RetryConfig, ConfigError> {
    if !config.enabled {
        return Ok(RetryConfig {
            max_attempts: 1,
            ..config.clone()
        });
    }
    if config.max_attempts < 2 {
        return Err(ConfigError::Invalid(
            "retry max_attempts must be at least 2".into(),
        ));
    }
    if config.max_wait < config.initial_wait {
        return Err(ConfigError::Invalid(
            "retry max_wait must be greater than or equal to initial_wait".into(),
        ));
    }
    Ok(config.clone())
}
