# Navire Publisher for Rust

A small Rust client for publishing operational events to Navire.

## Requirements

- Rust 1.80 or newer.
- Cargo.

## Installation

Add the library to `Cargo.toml`:

```toml
[dependencies]
navire-publisher = "0.1"
time = { version = "0.3", features = ["formatting"] }
```

## Quick start

```rust
use std::collections::BTreeMap;
use navire_publisher::{Config, Event, Publisher};
use time::OffsetDateTime;

let publisher = Publisher::new(Config::new("https://navire.example.com"))?;
let event = Event {
    key: "fake_cicd".into(),
    variant: "deployment_failed".into(),
    priority: None,
    idempotency_key: None,
    timestamp: OffsetDateTime::now_utc(),
    data: BTreeMap::from([(String::from("service"), "example-api".into())]),
};

publisher.send(&event)?;
```

`key`, `variant`, `timestamp`, and `data` are required. The timestamp is the producer's event time; Navire assigns its own processing timestamp after ingestion.

## Configuration

Retries are disabled by default. Enable them through `RetryConfig` when transport failures and HTTP `408`, `425`, `429`, or `5xx` responses should be retried. `Retry-After` is honored up to `max_wait`.

The publisher appends `/api/v1/events` to `base_url`. URL credentials, query parameters, and fragments are rejected.

## Errors and development

`ValidationError`, `ResponseError`, and `PublishError` expose the failure category and details. Authentication headers and local deduplication are intentionally outside the current public contract.

```sh
cargo fmt --all -- --check
cargo test --all-targets
cargo clippy --all-targets --all-features -- -D warnings
make all
```
