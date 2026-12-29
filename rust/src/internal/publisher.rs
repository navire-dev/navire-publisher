use serde_json::to_string;

use super::{
    config, event,
    failure::{self, PublishError},
    retry,
    sender::{SendError, Sender},
};

pub struct Publisher {
    sender: Sender,
    retry: config::RetryConfig,
}

impl Publisher {
    pub fn new(config: config::Config) -> Result<Self, PublishError> {
        let normalized = config::normalize(&config).map_err(PublishError::Configuration)?;
        let sender = Sender::new(normalized.endpoint, normalized.timeout)
            .map_err(|error| failed(0, error))?;
        Ok(Self {
            sender,
            retry: normalized.retry,
        })
    }

    pub fn send(&self, event: &event::Event) -> Result<(), PublishError> {
        event::validate(event).map_err(|error| PublishError::Validation(error.into()))?;
        let payload = to_string(event).map_err(|error| failed(0, error))?;
        (1..=self.retry.max_attempts).try_for_each(|attempt| self.attempt(&payload, attempt))
    }

    fn attempt(&self, payload: &str, attempt: usize) -> Result<(), PublishError> {
        match self.sender.send(payload) {
            Ok(()) => Ok(()),
            Err(error) if should_retry(&error, attempt, &self.retry) => {
                std::thread::sleep(delay_for(&error, &self.retry, attempt));
                Ok(())
            }
            Err(error) => Err(failed(attempt, error)),
        }
    }
}

fn should_retry(error: &SendError, attempt: usize, retry: &config::RetryConfig) -> bool {
    attempt < retry.max_attempts && is_retryable(error)
}

fn is_retryable(error: &SendError) -> bool {
    match error {
        SendError::Response(response) => {
            response.status_code == 408
                || response.status_code == 425
                || response.status_code == 429
                || response.status_code >= 500
        }
        SendError::Transport(_) => true,
    }
}

fn delay_for(
    error: &SendError,
    retry: &config::RetryConfig,
    attempt: usize,
) -> std::time::Duration {
    match error {
        SendError::Response(response) => response
            .retry_after
            .map(|delay| delay.min(retry.max_wait))
            .unwrap_or_else(|| retry::delay(retry.initial_wait, retry.max_wait, attempt)),
        _ => retry::delay(retry.initial_wait, retry.max_wait, attempt),
    }
}

fn failed(attempts: usize, error: impl std::error::Error + Send + Sync + 'static) -> PublishError {
    PublishError::Failed {
        attempts,
        source: Box::new(error),
    }
}

impl From<event::EventError> for failure::ValidationError {
    fn from(error: event::EventError) -> Self {
        Self {
            field: error.field,
            message: error.message,
        }
    }
}
