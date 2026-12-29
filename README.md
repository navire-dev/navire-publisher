# Navire Publisher

Native client libraries for publishing events to Navire.

## Overview

Navire Publisher provides a collection of lightweight, language-native libraries designed to simplify application integration with [Navire](https://navire.dev).

It provides a consistent interface for publishing events without requiring applications to implement and maintain their own HTTP communication layer.

Applications remain responsible for defining what they publish, while Navire handles how events are processed, routed, and delivered.

## Design Principles

- **Native integration:** Each library follows the conventions, idioms, and ecosystem standards of its target language.
- **Minimal configuration:** Connecting to a Navire instance should require as little configuration as possible.
- **Explicit event publishing:** Event-specific parameters are provided at publication time rather than bound to a client instance.
- **Transport abstraction:** HTTP communication, request serialization, and response handling are managed by the library.
- **Configurable reliability:** Timeouts and retry policies can be adapted to application requirements.
- **Independent versioning:** Each language implementation follows its own release lifecycle.
- **Minimal dependencies:** External dependencies are introduced only when necessary.

## Supported Languages

| Language | Status         | Documentation                   |
| -------- | -------------- | ------------------------------- |
| Go       | In development | [Documentation](./go/README.md) |
| JavaScript | In development | [Documentation](./js/README.md) |
| Rust     | In development | [Documentation](./rust/README.md) |

Additional language implementations will be introduced progressively.

Each implementation is distributed through its language's native package management ecosystem whenever applicable.

## How It Works

Navire Publisher acts as the communication layer between an application and a Navire instance.

```text
Application
     |
     v
Navire Publisher
     |
     | HTTP
     v
   Navire
     |
     v
Notification Providers
```

The integration follows three simple steps:

1. Initialize a publisher with the connection settings of a Navire instance.
2. Build an event using application-specific data.
3. Publish the event to Navire with an explicit occurrence timestamp.

A single publisher instance can be used to publish different events using different templates.

Producer authentication is not part of the current public client contract. It will be introduced after the Navire event-ingestion authentication protocol is defined.

Applications do not need to manage notification providers or implement provider-specific delivery logic.

## Scope

Navire Publisher focuses exclusively on event publication.

Its responsibilities include:

- Establishing communication with a Navire instance.
- Serializing and publishing events.
- Handling HTTP responses and communication errors.
- Managing configurable transport policies.

Administrative operations, template management, event processing, notification routing, and provider configuration are outside the scope of this project.

## Repository Structure

```text
navire-publisher/
├── go/
├── js/
├── rust/
├── LICENSE
└── README.md
```

Each language implementation is maintained in a dedicated directory containing its source code, tests, documentation, and package configuration.

## Versioning

Each implementation is versioned independently using [Semantic Versioning](https://semver.org/).

Release tags are prefixed with the corresponding language identifier:

```text
<language>/v<major>.<minor>.<patch>
```

For example:

```text
go/v1.0.0
```

This allows individual libraries to evolve and be released independently without affecting other implementations.

## Documentation

For installation instructions, configuration options, usage examples, and API references, refer to the documentation of the corresponding language implementation.

For information about Navire itself, visit the [official website](https://navire.dev).

## License

See the [LICENSE](./LICENSE) file for licensing information.
