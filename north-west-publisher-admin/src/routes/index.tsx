import { createFileRoute } from "@tanstack/solid-router";

export const Route = createFileRoute("/")({ component: Home });

function Home() {
  return (
    <div class="p-8">
      <h1 class="text-4xl font-bold">Welcome to North West Publisher Admin</h1>
      <p class="mt-4 text-lg">
        Edit <code>src/routes/index.tsx</code> to get started.
      </p>
    </div>
  );
}
