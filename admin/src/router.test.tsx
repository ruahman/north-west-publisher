import { RouterProvider, createMemoryHistory, createRouter } from "@tanstack/solid-router";
import { cleanup, render, screen } from "@solidjs/testing-library";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";

import { getRouter } from "./router";
import { routeTree } from "./routeTree.gen";

afterEach(() => {
  cleanup();
  vi.unstubAllEnvs();
});

describe("getRouter", () => {
  it("returns a new router each call", () => {
    expect(getRouter()).not.toBe(getRouter());
  });

  it("uses the generated route tree", () => {
    const router = getRouter();

    expect(router.routeTree).toBe(routeTree);
    expect(Object.keys(router.routesByPath)).toContain("/");
  });

  it("preloads on intent and restores scroll", () => {
    const { options } = getRouter();

    expect(options.defaultPreload).toBe("intent");
    expect(options.defaultPreloadStaleTime).toBe(0);
    expect(options.scrollRestoration).toBe(true);
  });
});

describe("routing", () => {
  it("shows the not-found message for an unknown path", async () => {
    const router = createRouter({
      routeTree,
      history: createMemoryHistory({ initialEntries: ["/does-not-exist"] }),
    });
    render(() => <RouterProvider router={router} />);

    expect(await screen.findByText("Not Found")).toBeTruthy();
    expect(screen.queryByRole("heading", { level: 1 })).toBeNull();
  });

  it("navigates from an unknown path back to home", async () => {
    const router = createRouter({
      routeTree,
      history: createMemoryHistory({ initialEntries: ["/does-not-exist"] }),
    });
    render(() => <RouterProvider router={router} />);
    await screen.findByText("Not Found");

    await router.navigate({ to: "/" });

    const heading = await screen.findByRole("heading", { level: 1 });
    expect(heading.textContent).toBe("Welcome to North West Publisher Admin");
  });
});

describe("getRouter on a sub-path (GitHub Pages)", () => {
  it("uses the default browser history and the Vite base path in normal builds", () => {
    vi.stubEnv("BASE_URL", "/north-west-publisher/x/");
    const { options } = getRouter();

    expect(options.basepath).toBe("/north-west-publisher/x/");
    expect(options.history).toBeUndefined();
  });

  it("uses hash history and a root basepath when VITE_ROUTER is hash", () => {
    vi.stubEnv("BASE_URL", "/north-west-publisher/x/");
    vi.stubEnv("VITE_ROUTER", "hash");
    const { options } = getRouter();

    expect(options.basepath).toBe("/");
    expect(options.history).toBeDefined();
  });

  it("ignores other VITE_ROUTER values", () => {
    vi.stubEnv("VITE_ROUTER", "browser");

    expect(getRouter().options.history).toBeUndefined();
  });
});
