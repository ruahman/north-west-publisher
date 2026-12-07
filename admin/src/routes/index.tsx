import { createResource, Match, Switch } from "solid-js";
import { createFileRoute } from "@tanstack/solid-router";

import { api } from "../api";

export const Route = createFileRoute("/")({ component: Home });

function Home() {
  const [message] = createResource(() => api.hello());

  return (
    <div class="p-8">
      <h1 class="text-4xl font-bold">Welcome to North West Publisher Admin</h1>
      <p class="mt-4 text-lg">
        Edit <code>src/routes/index.tsx</code> to get started.
      </p>
      <p class="mt-4 text-lg" data-testid="api-message">
        <Switch>
          <Match when={message.error}>
            Could not reach the API:{" "}
            {message.error instanceof Error ? message.error.message : String(message.error)}
          </Match>
          <Match when={message.loading}>Loading…</Match>
          <Match when={message()}>{message()}</Match>
        </Switch>
      </p>
    </div>
  );
}
