# Navire Publisher for JavaScript

A small, dependency-free JavaScript client for publishing operational events to Navire.

## Requirements

- Node.js 18 or newer.
- Native `fetch` and `AbortController`.

No bundler, TypeScript compiler, ESLint, or runtime dependency is required.

TypeScript users can install the same package. The package includes an `index.d.ts` declaration file, so editors and the TypeScript compiler get the public API without requiring this library to be compiled from TypeScript.

## Installation

```sh
npm install @navire-dev/navire-publisher
```

## Quick Start

```js
import { Publisher } from '@navire-dev/navire-publisher';

const publisher = new Publisher({
  baseURL: 'https://navire.example.com',
});

await publisher.send({
  key: 'fake_cicd',
  variant: 'deployment_failed',
  timestamp: new Date(),
  data: {
    service: 'example-api',
    version: '1.4.2',
  },
});
```

`key`, `variant`, `timestamp`, and `data` are required. The timestamp is the producer's event time; Navire currently assigns its own processing timestamp after ingestion.

## Configuration

```js
const publisher = new Publisher({
  baseURL: 'https://navire.example.com',
  timeout: 30_000,
  retry: {
    enabled: true,
    maxAttempts: 3,
    initialWait: 5_000,
    maxWait: 30_000,
    backoff: 'exponential',
  },
});
```

The publisher appends `/api/v1/events` to `baseURL`. URL credentials, query parameters, and fragments are rejected.

Retries are disabled by default. When enabled, they apply to transport failures and HTTP `408`, `425`, `429`, and `5xx` responses. `Retry-After` overrides calculated backoff up to `maxWait`.

## Cancellation

Pass an `AbortSignal` as the second argument:

```js
const controller = new AbortController();
const timeout = setTimeout(() => controller.abort(), 15_000);

try {
  await publisher.send(event, { signal: controller.signal });
} finally {
  clearTimeout(timeout);
}
```

The configured timeout applies to each HTTP attempt. The signal controls the full operation, including retry delays.

## Errors

- `ValidationError` identifies an invalid event field.
- `ConfigError` identifies invalid publisher configuration and has `error.code === ErrInvalidConfig`.
- `PublishError` reports the number of attempts and exposes the final cause through `error.cause`.
- `ResponseError` exposes `statusCode`, `code`, `message`, `fields`, and `retryAfter`.

The client does not log, terminate the process, generate authentication headers, or perform local deduplication.

## Development

```sh
npm test
npm run check
make all
make cov
```

The package uses Node's built-in test runner and has no production dependencies.
