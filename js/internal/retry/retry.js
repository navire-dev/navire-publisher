export const retryDelay = (policy, failedAttempt) => {
  return Math.min(policy.initialWait * (2 ** (failedAttempt - 1)), policy.maxWait);
};

export const wait = (delay, signal) => {
  if (delay <= 0) return Promise.resolve();
  return new Promise((resolve, reject) => {
    const timer = setTimeout(resolve, delay);
    signal?.addEventListener('abort', () => {
      clearTimeout(timer);
      reject(signal.reason instanceof Error ? signal.reason : new DOMException('The operation was aborted', 'AbortError'));
    }, { once: true });
  });
};
