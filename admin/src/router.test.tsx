import { RouterProvider, createMemoryHistory, createRouter } from "@tanstack/solid-router";
import { cleanup, render, screen } from "@solidjs/testing-library";
import { afterEach, describe, expect, it } from "vite-plus/test";

import { getRouter } from "./router";
import { routeTree } from "./routeTree.gen";

afterEach(cleanup);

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
