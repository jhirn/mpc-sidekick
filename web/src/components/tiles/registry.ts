import type { Component } from "svelte";
import type { CellView, TileKind } from "../../lib/qlink";
import MeterTile from "./MeterTile.svelte";
import ToggleTile from "./ToggleTile.svelte";
import ValueTile from "./ValueTile.svelte";

/** Q-Link tile bodies by kind. The cell frame (name, flash, bank) is QLinkCell's. */
export const TILES: Record<TileKind, Component<{ view: CellView }>> = {
  value: ValueTile,
  toggle: ToggleTile,
  bar: MeterTile,
  level: MeterTile,
  send: MeterTile,
  transpose: MeterTile,
  pan: MeterTile,
};
