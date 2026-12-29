export declare const ErrInvalidConfig: unique symbol;
export declare const ErrInvalidEvent: unique symbol;

export declare const BackoffExponential: 'exponential';

export interface RetryConfig {
  enabled?: boolean;
  maxAttempts?: number;
  initialWait?: number;
  maxWait?: number;
  backoff?: typeof BackoffExponential;
}

export interface Config {
  baseURL: string;
  timeout?: number;
  retry?: RetryConfig;
}

export declare const ConfigDefaults: Readonly<{
  timeout: number;
  maxAttempts: number;
  initialWait: number;
  maxWait: number;
}>;

export type PriorityValue = 'low' | 'normal' | 'high' | 'critical';

export declare const PriorityLow: 'low';
export declare const PriorityNormal: 'normal';
export declare const PriorityHigh: 'high';
export declare const PriorityCritical: 'critical';

export declare const Priority: Readonly<{
  low: typeof PriorityLow;
  normal: typeof PriorityNormal;
  high: typeof PriorityHigh;
  critical: typeof PriorityCritical;
}>;

export type EventValue = string | number | boolean | null;

export interface Event {
  key: string;
  variant: string;
  priority?: PriorityValue;
  idempotencyKey?: string;
  timestamp: Date;
  data: Record<string, EventValue>;
}

export declare const Event: Readonly<{
  fields: readonly ['key', 'variant', 'priority', 'idempotencyKey', 'timestamp', 'data'];
}>;

export interface SendOptions {
  signal?: AbortSignal;
}

export declare class ConfigError extends Error {
  readonly name: 'ConfigError';
  readonly code: typeof ErrInvalidConfig;
}

export declare class ValidationError extends Error {
  readonly name: 'ValidationError';
  readonly field: string;
  readonly code: typeof ErrInvalidEvent;
}

export interface ResponseFieldError {
  field: string;
  code: string;
  message: string;
}

export declare class ResponseError extends Error {
  readonly name: 'ResponseError';
  readonly statusCode: number;
  readonly code: string;
  readonly fields: readonly ResponseFieldError[];
  readonly retryAfter: number;
}

export declare class PublishError extends Error {
  readonly name: 'PublishError';
  readonly attempts: number;
  readonly cause: Error;
}

export declare class Publisher {
  constructor(config: Config);
  send(event: Event, options?: SendOptions): Promise<void>;
}
