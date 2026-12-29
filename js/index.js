import { normalizeConfig } from './internal/config/config.js';
import { validateEvent } from './internal/event/event.js';
import {
  ErrInvalidConfig,
  ErrInvalidEvent,
  ConfigError,
  PublishError,
  ResponseError,
  ValidationError,
  toPublicError,
} from './internal/failure/errors.js';
import { retryDelay, wait } from './internal/retry/retry.js';
import { createSender, isRetryable } from './internal/sender/sender.js';

export { ConfigError, ErrInvalidConfig, ErrInvalidEvent, PublishError, ResponseError, ValidationError };
export {
  BackoffExponential,
  ConfigDefaults,
  Priority,
  PriorityCritical,
  PriorityHigh,
  PriorityLow,
  PriorityNormal,
  RetryConfig,
} from './internal/config/config.js';
export { Event } from './internal/event/event.js';

export class Publisher {
  constructor(config, options = {}) {
    const normalized = normalizeConfig(config);
    const send = createSender(normalized.endpoint, options.fetch ?? globalThis.fetch);
    const retry = normalized.retry;
    this.send = async (event, sendOptions = {}) => {
      const signal = sendOptions?.signal;
      throwIfAborted(signal);
      validateEvent(event);
      const payload = JSON.stringify(event);
      const result = await runAttempts({ send, payload, signal, timeout: normalized.timeout, retry });
      throwIfFailed(result);
    };
  }
}

const runAttempts = async ({ send, payload, signal, timeout, retry }) => {
  const attempts = Array.from({ length: retry.maxAttempts }, (_, index) => index + 1);
  return attempts.reduce(
    async (previousPromise, attempt) => {
      const previous = await previousPromise;
      return previous.done ? previous : attemptPublication({ send, payload, signal, timeout, retry, attempt });
    },
    Promise.resolve({ done: false }),
  );
};

const attemptPublication = async ({ send, payload, signal, timeout, retry, attempt }) => {
  try {
    await send(payload, signal, timeout);
    return { done: true };
  } catch (error) {
    return handleAttemptFailure({ error, send, payload, signal, timeout, retry, attempt });
  }
};

const handleAttemptFailure = async ({ error, send, payload, signal, timeout, retry, attempt }) => {
  const finalAttempt = attempt === retry.maxAttempts;
  const stopped = signal?.aborted || finalAttempt || !isRetryable(error);
  if (stopped) return { done: true, error: new PublishError(attempt, toPublicError(signal?.aborted ? abortError(signal) : error)) };
  const delay = error instanceof ResponseError && error.retryAfter > 0
    ? Math.min(error.retryAfter, retry.maxWait)
    : retryDelay(retry, attempt);
  try {
    await wait(delay, signal);
    return { done: false };
  } catch (waitError) {
    return { done: true, error: new PublishError(attempt, waitError) };
  }
};

const throwIfAborted = (signal) => {
  if (signal?.aborted) throw new PublishError(0, abortError(signal));
};

const throwIfFailed = (result) => {
  if (result.error) throw result.error;
};

const abortError = (signal) => signal.reason instanceof Error
  ? signal.reason
  : new DOMException('The operation was aborted', 'AbortError');
