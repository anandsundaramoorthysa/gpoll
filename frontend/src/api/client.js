const API_BASE = import.meta.env.VITE_API_URL || "http://localhost:8080";
const WS_BASE = API_BASE.replace(/^http/, "ws");

const TOKEN_KEY = "gpoll_token";

export function getToken() {
  return localStorage.getItem(TOKEN_KEY);
}

export function setToken(token) {
  if (token) localStorage.setItem(TOKEN_KEY, token);
  else localStorage.removeItem(TOKEN_KEY);
}

async function attempt(path, method, headers, body) {
  const res = await fetch(`${API_BASE}${path}`, {
    method,
    headers,
    credentials: "include",
    body: body ? JSON.stringify(body) : undefined,
  });

  const isJson = res.headers.get("content-type")?.includes("application/json");
  const data = isJson ? await res.json() : null;

  if (!res.ok) {
    const err = new Error(data?.error || `Request failed (${res.status})`);
    err.status = res.status;
    throw err;
  }
  return data;
}

// GET requests get one retry on a transient failure (a 5xx, or the request
// never reaching the server at all) — e.g. a cold connection to the Redis/Mongo
// backends timing out on the very first hit after being idle. Retrying a GET
// is always safe; POST/PATCH are not retried since they're not idempotent.
async function request(path, { method = "GET", body, auth = false } = {}) {
  const headers = { "Content-Type": "application/json" };
  if (auth) {
    const token = getToken();
    if (token) headers.Authorization = `Bearer ${token}`;
  }

  try {
    return await attempt(path, method, headers, body);
  } catch (err) {
    const isTransient = method === "GET" && (err.status === undefined || err.status >= 500);
    if (!isTransient) throw err;
    await new Promise((resolve) => setTimeout(resolve, 400));
    return attempt(path, method, headers, body);
  }
}

export const api = {
  signup: (email, password) => request("/api/auth/signup", { method: "POST", body: { email, password } }),
  login: (email, password) => request("/api/auth/login", { method: "POST", body: { email, password } }),
  createPoll: (question, options) =>
    request("/api/polls", { method: "POST", auth: true, body: { question, options } }),
  getPoll: (id) => request(`/api/polls/${id}`, { auth: true }), // auth optional server-side; sent when logged in so "have you voted" is accurate
  getResults: (id) => request(`/api/polls/${id}/results`),
  vote: (id, optionId) => request(`/api/polls/${id}/vote`, { method: "POST", auth: true, body: { option_id: optionId } }),
  myPolls: () => request("/api/me/polls", { auth: true }),
  closePoll: (id) => request(`/api/polls/${id}/close`, { method: "PATCH", auth: true }),
  deletePoll: (id) => request(`/api/polls/${id}`, { method: "DELETE", auth: true }),
};

export function wsUrl(pollId) {
  return `${WS_BASE}/ws/polls/${pollId}`;
}
