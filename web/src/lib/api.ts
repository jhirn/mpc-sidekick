// POSTs to the relay. Every one carries X-Sidekick: 1: the relay refuses POSTs without it, so
// a form on another website can't drive the MPC (relay/guard.go).
export function post(path: string, body: Record<string, string> = {}) {
  return fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded", "X-Sidekick": "1" },
    body: new URLSearchParams(body).toString(),
  });
}
