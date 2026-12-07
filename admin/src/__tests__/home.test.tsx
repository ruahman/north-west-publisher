import { RouterProvider, createMemoryHistory, createRouter } from "@tanstack/solid-router";
import { cleanup, render, screen } from "@solidjs/testing-library";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";

import { api } from "../api";
import { routeTree } from "../routeTree.gen";

afterEach(cleanup);

function renderAt(path: string) {
  const router = createRouter({
    routeTree,
    history: createMemoryHistory({ initialEntries: [path] }),
  });
  render(() => <RouterProvider router={router} />);
  return router;
}

describe("home route", () => {
  it("renders the admin welcome heading", async () => {
    renderAt("/");

    const heading = await screen.findByRole("heading", { level: 1 });
    expect(heading.textContent).toBe("Welcome to North West Publisher Admin");
  });

  it("points the reader at the file to edit", async () => {
    renderAt("/");

    const code = await screen.findByText("src/routes/index.tsx");
    expect(code.tagName).toBe("CODE");
  });

  it("is served at the root path", async () => {
    const router = renderAt("/");

    await screen.findByRole("heading", { level: 1 });
    expect(router.state.location.pathname).toBe("/");
    expect(router.state.matches.at(-1)?.routeId).toBe("/");
  });

  it("shows the message from the API", async () => {
    vi.mocked(api.hello).mockResolvedValue("Hello, World!");
    renderAt("/");

    expect(await screen.findByText("Hello, World!")).toBeTruthy();
  });

  it("shows a loading state while the API call is pending", async () => {
    vi.mocked(api.hello).mockReturnValue(new Promise(() => {}));
    renderAt("/");

    expect(await screen.findByText("Loading…")).toBeTruthy();
  });

  it("shows the error when the API call fails", async () => {
    vi.mocked(api.hello).mockRejectedValue(new Error("boom"));
    renderAt("/");

    expect(await screen.findByText(/Could not reach the API:\s*boom/)).toBeTruthy();
  });
});
