// Buttons on the Controls tab. Each sends one relay command (relay/server.go allowedCommands
// or panelCommands). Meant to grow into the MPC XL's extra buttons for smaller MPCs.
export interface Control {
  action: string;
  label: string;
}

// Empty until the first XL buttons are verified on the device (docs/controls-inventory.md).
// New Track was removed: mpc.tracks.CreateTrack() fails on the Live III.
export const CONTROLS: Control[] = [];
