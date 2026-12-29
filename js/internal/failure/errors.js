export const ErrInvalidConfig = Symbol('ErrInvalidConfig');
export const ErrInvalidEvent = Symbol('ErrInvalidEvent');

export class ConfigError extends Error {
  constructor(message) {
    super(message);
    this.name = 'ConfigError';
    this.code = ErrInvalidConfig;
  }
}

export class ValidationError extends Error {
  constructor(field, message, code = ErrInvalidEvent) {
    super(`${field}: ${message}`);
    this.name = 'ValidationError';
    this.field = field;
    this.code = code;
  }
}

export class ResponseError extends Error {
  constructor(statusCode, { code = '', message = '', fields = [], retryAfter = 0 } = {}) {
    super(code && message ? `Navire returned HTTP ${statusCode} (${code}): ${message}` : `Navire returned HTTP ${statusCode}`);
    this.name = 'ResponseError';
    this.statusCode = statusCode;
    this.code = code;
    this.message = message;
    this.fields = fields;
    this.retryAfter = retryAfter;
  }
}

export class PublishError extends Error {
  constructor(attempts, cause) {
    super(`publish event after ${attempts} attempt(s): ${cause.message}`, { cause });
    this.name = 'PublishError';
    this.attempts = attempts;
  }
}

export const toPublicError = (error) => {
  return error;
};
