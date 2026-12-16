import { Tile, type TileSize } from "./Tile";
import { parseTiles, tileCode, tileName } from "@/lib/tiles";

export interface DiscardPileProps {
  /** Discards in the order they were thrown. */
  tiles: string;
  /** Index of the tile thrown to declare riichi; it lies sideways. */
  riichiIndex?: number;
  /** Tiles per row. Default 6, as a player lays their river. */
  perRow?: number;
  /** Tile kinds to emphasize, e.g. "5p". */
  highlight?: string;
  size?: TileSize;
  label?: string;
}

/** A player's discards, laid in rows in throwing order. */
export function DiscardPile({ tiles, riichiIndex, perRow = 6, highlight, size = "sm", label = "Discards" }: DiscardPileProps) {
  const parsed = parseTiles(tiles);
  const marked = new Set(parseTiles(highlight ?? "").map(tileCode));
  const rows: number[][] = [];
  for (let i = 0; i < parsed.length; i += perRow) {
    rows.push(Array.from({ length: Math.min(perRow, parsed.length - i) }, (_, k) => i + k));
  }
  const spoken = parsed
    .map((t, i) => `${i + 1}: ${tileName(t)}${i === riichiIndex ? " (riichi declared)" : ""}`)
    .join("; ");
  return (
    <div className="discards" role="group" aria-label={`${label}, in order. ${parsed.length === 0 ? "none" : spoken}`}>
      {rows.map((row, r) => (
        <ul key={r} className="tile-row" role="presentation" aria-hidden="true">
          {row.map((i) => (
            <li key={i}>
              <Tile tile={parsed[i]} size={size} sideways={i === riichiIndex} highlight={marked.has(tileCode(parsed[i]))} decorative />
            </li>
          ))}
        </ul>
      ))}
    </div>
  );
}
