import test from 'node:test';
import assert from 'node:assert/strict';
import { Publisher, PublishError, ResponseError, ValidationError } from './index.js';

const event = () => ({
  key: 'fake_cicd',
  variant: 'deployment_failed',
  timestamp: new Date('2026-12-29T12:00:00.123Z'),
  data: { service: 'example-api' },
});

const response = (status, body = {}, headers = {}) => {
  return new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json', ...headers } });
};

test('publishes the event with the Navire contract', async () => {
  let request;
  const publisher = new Publisher({ baseURL: 'https://navire.example.com' }, {
    fetch: async (url, options) => {
      request = { url, options };
      return response(202, { status: 'accepted' });
    },
  });

  await publisher.send(event());
  assert.equal(request.url, 'https://navire.example.com/api/v1/events');
  assert.equal(request.options.method, 'POST');
  assert.equal(request.options.headers.Authorization, undefined);
  assert.deepEqual(JSON.parse(request.options.body), { ...event(), timestamp: event().timestamp.toISOString() });
});

test('rejects invalid events before sending', async () => {
  let calls = 0;
  const publisher = new Publisher({ baseURL: 'https://navire.example.com' }, { fetch: async () => { calls += 1; return response(202); } });
  await assert.rejects(() => publisher.send({ ...event(), variant: '' }), (error) => {
    assert.ok(error instanceof ValidationError);
    assert.equal(error.field, 'variant');
    return true;
  });
  assert.equal(calls, 0);
});

test('retries transient failures with the same payload', async () => {
  const payloads = [];
  let attempts = 0;
  const publisher = new Publisher({
    baseURL: 'https://navire.example.com',
    retry: { enabled: true, maxAttempts: 2, initialWait: 1, maxWait: 1 },
  }, {
    fetch: async (_url, options) => {
      payloads.push(options.body);
      attempts += 1;
      return attempts === 1 ? response(503) : response(202);
    },
  });

  await publisher.send(event());
  assert.equal(attempts, 2);
  assert.equal(payloads[0], payloads[1]);
});

test('does not retry non-transient HTTP failures', async () => {
  let attempts = 0;
  const publisher = new Publisher({ baseURL: 'https://navire.example.com', retry: { enabled: true, maxAttempts: 3, initialWait: 1, maxWait: 1 } }, {
    fetch: async () => { attempts += 1; return response(400, { error: { code: 'validation_failed', message: 'invalid' } }); },
  });
  await assert.rejects(() => publisher.send(event()), (error) => {
    assert.ok(error instanceof PublishError);
    assert.ok(error.cause instanceof ResponseError);
    assert.equal(error.attempts, 1);
    return true;
  });
  assert.equal(attempts, 1);
});

test('honors AbortSignal during retry delay', async () => {
  const controller = new AbortController();
  const publisher = new Publisher({ baseURL: 'https://navire.example.com', retry: { enabled: true, maxAttempts: 2, initialWait: 60_000, maxWait: 60_000 } }, {
    fetch: async () => {
      controller.abort();
      return response(503);
    },
  });
  await assert.rejects(() => publisher.send(event(), { signal: controller.signal }), (error) => {
    assert.ok(error instanceof PublishError);
    assert.equal(error.attempts, 1);
    return true;
  });
});
