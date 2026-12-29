//! A small Rust client for publishing operational events to Navire.

mod internal;

pub use internal::config::ConfigError;
pub use internal::config::{BackoffStrategy, Config, RetryConfig, BACKOFF_EXPONENTIAL};
pub use internal::event::{
    Event, Priority, PRIORITY_CRITICAL, PRIORITY_HIGH, PRIORITY_LOW, PRIORITY_NORMAL,
};
pub use internal::failure::{FieldError, PublishError, ResponseError, ValidationError};
pub use internal::publisher::Publisher;
