// POSTs to the relay. Every one carries X-Sidekick: 1: the relay refuses POSTs without it, so
// a form on another website can't drive the MPC (relay/guard.go).
// The relay's "pair this device first": 403 with X-Sidekick-Pairing (never 401, which MPC
// Gateway's login would take as its password failing). Other 403s mean something else.
export function needsPairing(r: Response) {
  return r.status === 403 && r.headers.get("X-Sidekick-Pairing") === "required";
}

export function post(path: string, body: Record<string, string> = {}) {
  return fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded", "X-Sidekick": "1" },
    body: new URLSearchParams(body).toString(),
  });
}
