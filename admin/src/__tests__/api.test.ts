import { afterEach, describe, expect, it, vi } from "vite-plus/test";

import { ApiError, createClient } from "../api/client";
import { createApi } from "../api";
import { createMock } from "../api/mock";

afterEach(() => vi.unstubAllGlobals());

describe("createClient", () => {
  it("GETs the base URL and returns the body", async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response("Hello, World!"));
    vi.stubGlobal("fetch", fetchMock);

    expect(await createClient("https://x.test/").hello()).toBe("Hello, World!");
    expect(fetchMock).toHaveBeenCalledWith("https://x.test/", undefined);
  });

  it("throws ApiError on a non-2xx response", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response("no", { status: 503 })));

    const err = await createClient("https://x.test")
      .hello()
      .catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect((err as ApiError).status).toBe(503);
  });
});

describe("createMock", () => {
  it("returns canned data without touching the network", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);

    expect(await createMock(0).hello()).toBe("Hello from the mock API");
    expect(fetchMock).not.toHaveBeenCalled();
  });
});

describe("createApi", () => {
  const env = (e: Partial<ImportMetaEnv>) => e as ImportMetaEnv;

  it("uses the mock when VITE_API_MOCK is true", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);

    expect(await createApi(env({ VITE_API_MOCK: "true" })).hello()).toBe("Hello from the mock API");
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("uses the real client otherwise, honouring VITE_API_URL", async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response("real"));
    vi.stubGlobal("fetch", fetchMock);

    const api = createApi(env({ VITE_API_MOCK: "false", VITE_API_URL: "https://y.test" }));
    expect(await api.hello()).toBe("real");
    expect(fetchMock).toHaveBeenCalledWith("https://y.test/", undefined);
  });
});
