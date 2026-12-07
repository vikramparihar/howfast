import type { TestConfig, WorkerUpdate } from "../lib/speedtest-types";

function mbps(bytes: number, ms: number): number {
  if (ms < 50) return 0;
  return (bytes * 8) / (ms / 1000) / 1_000_000;
}

const CRYPTO_BYTES_MAX = 65536;

function randomPayload(size: number): Uint8Array {
  const buf = new Uint8Array(size);
  for (let off = 0; off < size; off += CRYPTO_BYTES_MAX) {
    const end = Math.min(off + CRYPTO_BYTES_MAX, size);
    crypto.getRandomValues(buf.subarray(off, end));
  }
  return buf;
}

async function uploadChunk(
  url: string,
  chunkBytes: number,
  signal: AbortSignal,
  onBytes: (n: number) => void,
) {
  const buf = randomPayload(chunkBytes);
  const res = await fetch(url, {
    method: "POST",
    body: buf,
    headers: { "Content-Type": "application/octet-stream" },
    cache: "no-store",
    signal,
  });
  if (res.status === 429) {
    throw new Error("The server is busy or the data limit was reached. Please try again later.");
  }
  if (!res.ok) {
    throw new Error(`upload HTTP ${res.status}`);
  }
  await res.arrayBuffer();
  onBytes(buf.byteLength);
}

function rollingMbps(
  marks: { t: number; bytes: number }[],
  totalBytes: number,
  now: number,
  windowMs: number,
): number {
  const cutoff = now - windowMs;
  let anchor = marks[0];
  for (let i = marks.length - 1; i >= 0; i--) {
    if (marks[i].t <= cutoff) {
      anchor = marks[i];
      break;
    }
  }
  return mbps(totalBytes - anchor.bytes, now - anchor.t);
}

function median(values: number[]): number {
  if (!values.length) return 0;
  const sorted = [...values].sort((a, b) => a - b);
  const mid = Math.floor(sorted.length / 2);
  return sorted.length % 2 === 0 ? (sorted[mid - 1] + sorted[mid]) / 2 : sorted[mid];
}

function runTest(config: TestConfig): Promise<number> {
  return new Promise((resolve, reject) => {
    const controller = new AbortController();
    let settled = false;
    const finish = (value: number) => {
      if (settled) return;
      settled = true;
      clearInterval(watchdog);
      controller.abort();
      resolve(value);
    };

    let totalBytes = 0;
    const started = performance.now();
    const marks: { t: number; bytes: number }[] = [{ t: started, bytes: 0 }];
    let lastReport = 0;
    const rampEnd = started + config.rampUpMs;
    const speedSamples: { t: number; mbps: number }[] = [];
    const ROLLING_MS = 1000;

    const sampleSpeed = (now: number): number => {
      if (now - started < 400) return 0;
      return rollingMbps(marks, totalBytes, now, ROLLING_MS);
    };

    const report = (force = false) => {
      if (settled) return;
      const now = performance.now();
      if (!force && now - lastReport < 200) return;
      lastReport = now;

      const speed = sampleSpeed(now);
      if (speed > 0) {
        postMessage({ type: "progress", mbps: Math.round(speed * 10) / 10 } satisfies WorkerUpdate);
        speedSamples.push({ t: now, mbps: speed });
        if (speedSamples.length > 60) speedSamples.shift();
      }

      const elapsed = now - started;
      if (now >= rampEnd && elapsed >= config.rampUpMs + 2500) {
        const window = speedSamples.filter((s) => s.t >= now - 1500 && s.mbps > 0);
        if (window.length >= 4) {
          const speeds = window.map((s) => s.mbps);
          const min = Math.min(...speeds);
          const max = Math.max(...speeds);
          const mid = (min + max) / 2;
          if (mid > 0 && ((max - min) / mid) * 100 <= config.stabilityPercent) {
            finish(median(speeds));
            return;
          }
        }
      }

      if (elapsed >= config.maxDurationMs) {
        const recent = speedSamples.filter((s) => s.t >= now - 2000 && s.mbps > 0).map((s) => s.mbps);
        finish(recent.length ? median(recent) : sampleSpeed(now));
      }
    };

    const onBytes = (n: number) => {
      totalBytes += n;
      marks.push({ t: performance.now(), bytes: totalBytes });
      if (marks.length > 80) marks.shift();
      report();
    };

    const workers = Array.from({ length: config.parallel }, () =>
      (async () => {
        while (!controller.signal.aborted) {
          try {
            await uploadChunk(config.uploadUrl, config.chunkBytes, controller.signal, onBytes);
          } catch (e) {
            if (controller.signal.aborted) return;
            throw e;
          }
        }
      })(),
    );

    Promise.all(workers).catch(reject);

    const watchdog = setInterval(() => report(true), 250);
  });
}

self.onmessage = (ev: MessageEvent<{ type: "start"; config: TestConfig }>) => {
  if (ev.data.type !== "start") return;
  runTest(ev.data.config)
    .then((finalMbps) => {
      const rounded = Math.round(finalMbps * 10) / 10;
      postMessage({ type: "done", mbps: rounded } satisfies WorkerUpdate);
    })
    .catch((err: unknown) => {
      const message = err instanceof Error ? err.message : "Upload test failed";
      postMessage({ type: "error", message } satisfies WorkerUpdate);
    });
};