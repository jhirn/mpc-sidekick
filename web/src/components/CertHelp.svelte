<script lang="ts">
  // How to trust this MPC's certificate, per platform; this device's opens first.
  type Platform = "ios" | "mac" | "android" | "windows";
  const ua = navigator.userAgent;
  // iPadOS reports itself as a Mac; touch gives it away.
  const here: Platform | null = /iPhone|iPad|iPod/.test(ua) || (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1)
    ? "ios"
    : /Android/.test(ua)
      ? "android"
      : /Macintosh/.test(ua)
        ? "mac"
        : /Windows/.test(ua)
          ? "windows"
          : null;
  const https = `https://${location.host}/`;
  const STEPS: [Platform, string, string[]][] = [
    [
      "ios",
      "iPhone and iPad",
      [
        "Open this page in Safari and tap Install certificate. Tap Allow when Safari asks to download a configuration profile.",
        "Open the Settings app: General > VPN & Device Management. Tap “MPC Sidekick CA”, then Install (enter your passcode when asked) and Install again.",
        "Still in Settings: General > About > Certificate Trust Settings. Turn on “MPC Sidekick CA” and confirm.",
        `Open ${https} again: no more warning. For the Home Screen app, delete its icon and add it again from Safari at that address.`,
      ],
    ],
    [
      "mac",
      "Mac",
      [
        "Click Install certificate. The file mpc-sidekick-ca.crt goes to Downloads.",
        "Double-click it. Keychain Access opens and adds it to the login keychain.",
        "In Keychain Access, double-click “MPC Sidekick CA”, open Trust, and set “When using this certificate” to Always Trust. Close the window and enter your password.",
        `Reload ${https} (Safari and Chrome use the keychain; Firefox has its own list: Settings > Privacy & Security > View Certificates > Authorities > Import).`,
      ],
    ],
    [
      "android",
      "Android",
      [
        "Tap Install certificate to download mpc-sidekick-ca.crt.",
        "Open Settings and search for “CA certificate” (usually Security > More security settings > Encryption & credentials > Install a certificate > CA certificate). Tap Install anyway and pick the file.",
        `Reload ${https} in Chrome.`,
      ],
    ],
    [
      "windows",
      "Windows",
      [
        "Click Install certificate, then open mpc-sidekick-ca.crt from Downloads.",
        "Click Install Certificate, choose Current User, then “Place all certificates in the following store” > Trusted Root Certification Authorities. Finish and confirm.",
        `Restart the browser and open ${https}.`,
      ],
    ],
  ];
  const ordered = [...STEPS].sort(([a], [b]) => Number(b === here) - Number(a === here));
</script>

<div class="-mt-1 mb-2 text-xs text-dim">
  <p class="mb-1.5">
    Without it the page still works: tap past the browser's warning (Safari: Show Details > visit this website). Trusting
    it removes the warning. The certificate belongs to this MPC alone: it was made there, and its key never leaves it.
  </p>
  {#each ordered as [id, name, steps] (id)}
    <details class="border-t border-line py-1.5" open={id === here}>
      <summary class="cursor-pointer text-fg">How to trust it on {name}</summary>
      <ol class="mt-1.5 ml-4 list-decimal space-y-1">
        {#each steps as step, i (i)}<li>{step}</li>{/each}
      </ol>
    </details>
  {/each}
</div>
