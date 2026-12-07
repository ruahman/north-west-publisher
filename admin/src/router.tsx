import { createHashHistory, createRouter as createTanStackRouter } from "@tanstack/solid-router";
import { routeTree } from "./routeTree.gen";

export function getRouter() {
  // GitHub Pages serves each app from a sub-path and has a single root 404.html, so
  // deep links would 404 on refresh. Pages builds set VITE_ROUTER=hash to keep the
  // route in the URL hash instead; in that mode the base path is not part of the route.
  const hash = import.meta.env.VITE_ROUTER === "hash";

  const router = createTanStackRouter({
    routeTree,
    basepath: hash ? "/" : import.meta.env.BASE_URL,
    history: hash ? createHashHistory() : undefined,

    scrollRestoration: true,
    defaultPreload: "intent",
    defaultPreloadStaleTime: 0,
  });

  return router;
}

declare module "@tanstack/solid-router" {
  interface Register {
    router: ReturnType<typeof getRouter>;
  }
}
