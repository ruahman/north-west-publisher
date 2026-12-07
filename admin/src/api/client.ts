/** Contract implemented by both `client.ts` (real) and `mock.ts` (fake). Extend here first. */
export interface Api {
  /** GET / — the API's hello endpoint. */
  hello: () => Promise<string>;
}

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

export const DEFAULT_API_URL = "https://api.north-west-publisher.org";

export function createClient(baseUrl: string = DEFAULT_API_URL): Api {
  const root = baseUrl.replace(/\/+$/, "");

  async function request(path: string, init?: RequestInit): Promise<Response> {
    const res = await fetch(`${root}${path}`, init);
    if (!res.ok) {
      throw new ApiError(res.status, `${init?.method ?? "GET"} ${path} failed: ${res.status}`);
    }
    return res;
  }

  return {
    async hello() {
      return (await request("/")).text();
    },
  };
}
