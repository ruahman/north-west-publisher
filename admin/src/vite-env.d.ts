/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** "true" serves fake data from src/api/mock.ts instead of calling the API. */
  readonly VITE_API_MOCK?: string;
  /** Base URL of the API; defaults to https://api.north-west-publisher.org. */
  readonly VITE_API_URL?: string;
  readonly VITE_ROUTER?: string;
}
