import { beforeEach, vi } from "vite-plus/test";

import { api } from "./api";

// jsdom doesn't implement scrolling, and the router calls it for scroll restoration.
window.scrollTo = () => {};

// Keep tests off the network; individual tests override `api.hello`.
vi.mock("./api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./api")>()),
  api: { hello: vi.fn() },
}));

beforeEach(() => {
  vi.mocked(api.hello).mockReset().mockResolvedValue("Hello from tests");
});
