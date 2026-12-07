import type { Api } from "./client";

const delay = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms));

/** Fake API for developing the UI before the real endpoints exist. */
export function createMock(latencyMs = 150): Api {
  return {
    async hello() {
      await delay(latencyMs);
      return "Hello from the mock API";
    },
  };
}
