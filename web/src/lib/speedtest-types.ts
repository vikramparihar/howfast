export interface TestConfig {
  downloadUrl: string;
  uploadUrl: string;
  pingUrl: string;
  parallel: number;
  chunkBytes: number;
  maxDurationMs: number;
  stabilityPercent: number;
  rampUpMs: number;
}

export type WorkerInMessage = { type: "start"; config: TestConfig };

export type WorkerUpdate =
  | { type: "progress"; mbps: number }
  | { type: "done"; mbps: number }
  | { type: "error"; message: string };