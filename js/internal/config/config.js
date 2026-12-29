import { ConfigError } from '../failure/errors.js';

export const BackoffExponential = 'exponential';
export const ConfigDefaults = Object.freeze({ timeout: 10_000, maxAttempts: 3, initialWait: 5_000, maxWait: 30_000 });
export const RetryConfig = Object.freeze({ BackoffExponential });
export const PriorityLow = 'low';
export const PriorityNormal = 'normal';
export const PriorityHigh = 'high';
export const PriorityCritical = 'critical';
export const Priority = Object.freeze({ low: PriorityLow, normal: PriorityNormal, high: PriorityHigh, critical: PriorityCritical });

const endpointPath = '/api/v1/events';

export const normalizeConfig = (config = {}) => {
  const base = String(config.baseURL ?? '').trim();
  if (!base) throw new ConfigError('invalid publisher configuration: base URL is required');
  let url;
  try { url = new URL(base); } catch (error) { throw new ConfigError(`invalid publisher configuration: base URL: ${error.message}`); }
  if (!['http:', 'https:'].includes(url.protocol)) throw new ConfigError('invalid publisher configuration: base URL scheme must be http or https');
  if (!url.host) throw new ConfigError('invalid publisher configuration: base URL host is required');
  if (url.username || url.password) throw new ConfigError('invalid publisher configuration: base URL userinfo is not allowed');
  if (url.search || url.hash) throw new ConfigError('invalid publisher configuration: base URL query and fragment are not allowed');
  url.pathname = `${url.pathname.replace(/\/$/, '')}${endpointPath}`;

  const timeout = config.timeout ?? ConfigDefaults.timeout;
  if (!Number.isFinite(timeout) || timeout < 0) throw new ConfigError('invalid publisher configuration: timeout must not be negative');
  const retry = normalizeRetry(config.retry ?? {});
  return { endpoint: url.toString(), timeout, retry };
};

const normalizeRetry = (config) => {
  if (!config.enabled) return { maxAttempts: 1, initialWait: 0, maxWait: 0, backoff: BackoffExponential };
  const maxAttempts = config.maxAttempts ?? ConfigDefaults.maxAttempts;
  const initialWait = config.initialWait ?? ConfigDefaults.initialWait;
  const maxWait = config.maxWait ?? ConfigDefaults.maxWait;
  const backoff = config.backoff ?? BackoffExponential;
  if (!Number.isInteger(maxAttempts) || maxAttempts < 2) throw new ConfigError('invalid publisher configuration: retry maxAttempts must be at least 2');
  if (!Number.isFinite(initialWait) || initialWait < 0) throw new ConfigError('invalid publisher configuration: retry initialWait must not be negative');
  if (!Number.isFinite(maxWait) || maxWait < initialWait) throw new ConfigError('invalid publisher configuration: retry maxWait must be greater than or equal to initialWait');
  if (backoff !== BackoffExponential) throw new ConfigError(`invalid publisher configuration: unsupported retry backoff ${backoff}`);
  return { maxAttempts, initialWait, maxWait, backoff };
};
