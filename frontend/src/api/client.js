const API_BASE = import.meta.env.VITE_API_URL || "http://localhost:8080";
const WS_BASE = API_BASE.replace(/^http/, "ws");

const TOKEN_KEY = "pollwave_token";

export function getToken() {
  return localStorage.getItem(TOKEN_KEY);
}

export function setToken(token) {
  if (token) localStorage.setItem(TOKEN_KEY, token);
  else localStorage.removeItem(TOKEN_KEY);
}

async function request(path, { method = "GET", body, auth = false } = {}) {
  const headers = { "Content-Type": "application/json" };
  if (auth) {
    const token = getToken();
    if (token) headers.Authorization = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE}${path}`, {
    method,
    headers,
    credentials: "include",
    body: body ? JSON.stringify(body) : undefined,
  });

  const isJson = res.headers.get("content-type")?.includes("application/json");
  const data = isJson ? await res.json() : null;

  if (!res.ok) {
    throw new Error(data?.error || `Request failed (${res.status})`);
  }
  return data;
}

export const api = {
  signup: (email, password) => request("/api/auth/signup", { method: "POST", body: { email, password } }),
  login: (email, password) => request("/api/auth/login", { method: "POST", body: { email, password } }),
  createPoll: (question, options) =>
    request("/api/polls", { method: "POST", auth: true, body: { question, options } }),
  getPoll: (id) => request(`/api/polls/${id}`),
  getResults: (id) => request(`/api/polls/${id}/results`),
  vote: (id, optionId) => request(`/api/polls/${id}/vote`, { method: "POST", body: { option_id: optionId } }),
  myPolls: () => request("/api/me/polls", { auth: true }),
  closePoll: (id) => request(`/api/polls/${id}/close`, { method: "PATCH", auth: true }),
};

export function wsUrl(pollId) {
  return `${WS_BASE}/ws/polls/${pollId}`;
}
