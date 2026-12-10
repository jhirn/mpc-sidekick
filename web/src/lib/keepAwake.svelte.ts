// Keep the screen on (the cup in the header): the Screen Wake Lock API. Browsers offer it only
// on secure pages, which the relay's HTTPS makes this one. Not remembered: tap it each time.
// The browser drops the lock when the page is hidden, so it's taken again when it comes back.

type Sentinel = { release(): Promise<void>; addEventListener(t: "release", f: () => void): void };
type WakeLock = { request(t: "screen"): Promise<Sentinel> };
const wakeLock = (navigator as Navigator & { wakeLock?: WakeLock }).wakeLock;

class KeepAwake {
  readonly supported = !!wakeLock && window.isSecureContext;
  /** The user wants the screen kept on. */
  on = $state(false);
  /** A lock is held right now. */
  held = $state(false);
  private lock: Sentinel | null = null;

  constructor() {
    document.addEventListener("visibilitychange", () => {
      if (this.on && document.visibilityState === "visible" && !this.lock) void this.take();
    });
  }

  toggle() {
    this.on = !this.on;
    if (this.on) void this.take();
    else {
      void this.lock?.release().catch(() => {});
      this.lock = null;
      this.held = false;
    }
  }

  private async take() {
    try {
      const lock = await wakeLock!.request("screen");
      if (!this.on) return void lock.release();
      this.lock = lock;
      this.held = true;
      lock.addEventListener("release", () => {
        if (this.lock === lock) this.lock = null;
        this.held = false;
      });
    } catch {
      this.held = false;
    }
  }
}

export const keepAwake = new KeepAwake();
