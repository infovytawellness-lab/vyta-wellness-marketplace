// Same-origin proxy: the browser calls /backend/*, this forwards to the Go API.
// VYTA_API_URL is read per request, so changing it only needs a restart, not a rebuild,
// and the API's CORS allow-list doesn't need to include the admin's origin.

const FORWARD_REQUEST = ["authorization", "content-type", "accept", "x-request-id"];
const FORWARD_RESPONSE = ["content-type", "cache-control", "location", "retry-after", "x-request-id"];
const TUNNEL_API = "http://127.0.0.1:18080";
const LOCAL_API = "http://127.0.0.1:8080";

function apiBase(): string {
  return (process.env.VYTA_API_URL?.trim() || TUNNEL_API).replace(/\/+$/, "");
}

async function proxy(request: Request, ctx: { params: Promise<{ path: string[] }> }) {
  const { path } = await ctx.params;
  const url = new URL(request.url);
  const base = apiBase();
  const target = `${base}/${path.map(encodeURIComponent).join("/")}${url.search}`;

  const headers = new Headers();
  for (const h of FORWARD_REQUEST) {
    const v = request.headers.get(h);
    if (v) headers.set(h, v);
  }

  let upstream: Response;
  try {
    upstream = await fetch(target, {
      method: request.method,
      headers,
      body: request.method === "GET" || request.method === "HEAD" ? undefined : await request.arrayBuffer(),
      cache: "no-store",
      redirect: "manual",
      signal: AbortSignal.timeout(15000),
    });
  } catch {
    const advice = base === TUNNEL_API
      ? "Open the SSH tunnel to the production API, then try again."
      : base === LOCAL_API
        ? "Start the local Go API and PostgreSQL with Docker Compose, then try again."
        : "Check that the Go API is running and VYTA_API_URL is correct.";
    return Response.json(
      { error: { code: "api_unreachable", message: `The admin server could not reach the backend. ${advice}` } },
      { status: 502, headers: { "Cache-Control": "no-store" } },
    );
  }

  const out = new Headers();
  for (const h of FORWARD_RESPONSE) {
    const v = upstream.headers.get(h);
    if (v) out.set(h, v);
  }
  const body = upstream.status === 204 || upstream.status === 304 ? null : await upstream.arrayBuffer();
  return new Response(body, { status: upstream.status, headers: out });
}

export { proxy as GET, proxy as POST, proxy as PUT, proxy as HEAD };
