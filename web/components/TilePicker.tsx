"use client";
import { parseTiles, tileName } from "@/lib/tiles";
import { Tile } from "./Tile";

export type PickState = "right" | "wrong" | "missed";

const MARK: Record<PickState, string> = { right: "✓", wrong: "✗", missed: "!" };
const SPOKEN: Record<PickState, string> = { right: "correct", wrong: "not a wait", missed: "a wait you missed" };

interface Props {
  /** Tile codes to offer, e.g. ["1m", ..., "9m"]. */
  tiles: string[];
  selected: ReadonlySet<string>;
  onToggle: (code: string) => void;
  /** After checking: how each tile turned out. Tiles not listed show no mark. */
  states?: Readonly<Record<string, PickState>>;
  disabled?: boolean;
  label: string;
}

/** A row of tile buttons to choose from. Each is a toggle button with a spoken name. */
export function TilePicker({ tiles, selected, onToggle, states = {}, disabled, label }: Props) {
  return (
    <ul className="tile-row picker" role="list" aria-label={label}>
      {tiles.map((code) => {
        const st = states[code];
        const name = tileName(parseTiles(code)[0]);
        return (
          <li key={code}>
            <button type="button" className="tile-button picker-button" aria-pressed={selected.has(code)} disabled={disabled}
              aria-label={st ? `${name}, ${SPOKEN[st]}` : name} data-state={st} onClick={() => onToggle(code)}>
              <Tile tile={code} size="md" decorative />
              <span className="picker-mark" aria-hidden="true">{st ? MARK[st] : ""}</span>
            </button>
          </li>
        );
      })}
    </ul>
  );
}
