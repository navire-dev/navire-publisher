import { ResponseError } from '../failure/errors.js';

export const createSender = (endpoint, fetchImpl) => {
  if (typeof fetchImpl !== 'function') throw new Error('global fetch is required');
  return async (payload, signal, timeout) => {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(new DOMException('The request timed out', 'TimeoutError')), timeout);
    const abort = () => controller.abort(signal.reason);
    signal?.addEventListener('abort', abort, { once: true });
    try {
      const response = await fetchImpl(endpoint, {
        method: 'POST',
        headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
        body: payload,
        signal: controller.signal,
      });
      if (response.ok) return;
      throw await responseError(response);
    } catch (error) {
      if (error instanceof ResponseError) throw error;
      throw error;
    } finally {
      clearTimeout(timer);
      signal?.removeEventListener('abort', abort);
    }
  };
};

export const isRetryable = (error) => {
  return !(error instanceof ResponseError) || [408, 425, 429].includes(error.statusCode) || error.statusCode >= 500;
};

const responseError = async (response) => {
  let body = {};
  try { body = await response.json(); } catch { /* plain-text responses have no structured details */ }
  const retryAfter = parseRetryAfter(response.headers.get('retry-after'));
  return new ResponseError(response.status, { ...body.error, retryAfter });
};

const parseRetryAfter = (value) => {
  if (!value) return 0;
  const seconds = Number.parseInt(value, 10);
  if (Number.isFinite(seconds) && seconds >= 0) return seconds * 1000;
  const date = Date.parse(value);
  return Number.isNaN(date) ? 0 : Math.max(0, date - Date.now());
};
