import { createClient } from "./client";
import { createMock } from "./mock";

export type { Api } from "./client";
export { ApiError } from "./client";

/** `VITE_API_MOCK=true` selects the mock; anything else uses the real client. */
export function createApi(env: ImportMetaEnv = import.meta.env) {
  return env.VITE_API_MOCK === "true" ? createMock() : createClient(env.VITE_API_URL || undefined);
}

export const api = createApi();
