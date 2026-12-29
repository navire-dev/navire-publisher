import { ErrInvalidEvent, ValidationError } from '../failure/errors.js';

export const Event = Object.freeze({
  fields: ['key', 'variant', 'priority', 'idempotencyKey', 'timestamp', 'data'],
});

const keyPattern = /^[a-z0-9][a-z0-9_-]*$/;
const identifierPattern = /^[A-Za-z0-9][A-Za-z0-9._-]*$/;
const priorities = new Set(['', 'low', 'normal', 'high', 'critical']);

export const validateEvent = (event) => {
  if (!event || typeof event !== 'object') throw invalid('event', 'is required');
  if (!keyPattern.test(event.key ?? '') || [...event.key].length > 50) throw invalid('key', "must contain 1 to 50 lowercase letters, digits, '-' or '_' and start with a letter or digit");
  if (!identifierPattern.test(event.variant ?? '') || [...event.variant].length > 80) throw invalid('variant', "must contain 1 to 80 letters, digits, '.', '_' or '-' and start with a letter or digit");
  if (!priorities.has(event.priority ?? '')) throw invalid('priority', 'must be low, normal, high, or critical');
  if (event.idempotencyKey !== undefined && [...String(event.idempotencyKey)].length > 128) throw invalid('idempotencyKey', 'must not exceed 128 characters');
  if (!(event.timestamp instanceof Date) || Number.isNaN(event.timestamp.getTime())) throw invalid('timestamp', 'must be a valid Date');
  if (!event.data || typeof event.data !== 'object' || Array.isArray(event.data)) throw invalid('data', 'is required and must be an object');
  validateData(event.data);
};

const validateData = (data) => {
  const entries = Object.entries(data);
  if (entries.length > 64) throw invalid('data', 'must not contain more than 64 keys');
  entries.forEach(([key, value]) => {
    const field = `data[${JSON.stringify(key)}]`;
    if (!identifierPattern.test(key) || [...key].length > 64) throw invalid(field, "key must contain 1 to 64 letters, digits, '.', '_' or '-' and start with a letter or digit");
    validateDataValue(field, value);
  });
};

const validateDataValue = (field, value) => {
  if (value === null || typeof value === 'boolean') return;
  if (typeof value === 'number') return validateNumber(field, value);
  if (typeof value === 'string') return validateString(field, value);
  throw invalid(field, 'must be a string, number, boolean, or null');
};

const validateNumber = (field, value) => {
  if (!Number.isFinite(value)) throw invalid(field, 'must be a finite number');
};

const validateString = (field, value) => {
  if ([...value].length > 4096) throw invalid(field, 'must not exceed 4096 characters');
};

const invalid = (field, message) => {
  return new ValidationError(field, message, ErrInvalidEvent);
};
