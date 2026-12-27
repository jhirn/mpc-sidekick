/** How long the add-in gets to report the picked Q-Link before it's asked again. */
export const SELECT_RETRY_MS = 2000;

/**
 * Whether to tell the add-in which Q-Link to report (q: 1-16, 0 none): always when the pick
 * changed, and again when it isn't reporting it, because MPC restarted and forgot. Only the modes
 * MPC learns in have anything to report, so in the others it isn't asked again.
 */
export function shouldSelect(s: {
  q: number;
  sent: number; // the last one sent, -1 none
  sinceSent: number; // ms
  reported: number | null; // the Q-Link the add-in reports (1-16)
  learnMode: boolean;
}): boolean {
  if (s.q !== s.sent) return true;
  if (s.q === 0 || !s.learnMode || s.reported === s.q) return false;
  return s.sinceSent >= SELECT_RETRY_MS;
}
