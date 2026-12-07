// Buttons on the Controls tab. Each sends one relay command (relay/server.go allowedCommands
// or panelCommands). Meant to grow into the MPC XL's extra buttons for smaller MPCs.
export interface Control {
  action: string;
  label: string;
}

export const CONTROLS: Control[] = [{ action: "new", label: "＋ New Track" }];
