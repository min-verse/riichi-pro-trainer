import { Meld } from "./Meld";
import { Tile, type TileSize } from "./Tile";
import { parseTiles, tileCode, tileName, type MeldData } from "@/lib/tiles";

export interface HandProps {
  /** Concealed tiles in compact notation. Shown in the order given. */
  tiles: string;
  melds?: MeldData[];
  /** Shown apart from the rest, as a just-drawn or winning tile. */
  winTile?: string;
  /** Text shown before the winning tile, such as "Ron:" or "Tsumo:". */
  winLabel?: string;
  /** Text shown before the first tile, such as "Dora indicator:". */
  caption?: string;
  /** Tile kinds to emphasize, e.g. "5p" (every 5p in the hand is ringed). */
  highlight?: string;
  size?: TileSize;
  /** Accessible name of the list. */
  label?: string;
  /** Makes each concealed tile a button. `index` counts from the left. */
  onTileClick?: (index: number, tile: string) => void;
  /** Indexes of concealed tiles marked as chosen (with onTileClick). */
  selected?: readonly number[];
}

/** A hand: concealed tiles, then the winning tile apart, then declared melds. */
export function Hand({ tiles, melds = [], winTile, winLabel, caption, highlight, size = "md", label = "Hand", onTileClick, selected = [] }: HandProps) {
  const parsed = parseTiles(tiles);
  const marked = new Set(parseTiles(highlight ?? "").map(tileCode));
  return (
    <div className="hand">
      {caption ? <span className="tile-caption">{caption}</span> : null}
      <ul className="tile-row" role="list" aria-label={label}>
        {parsed.map((t, i) => {
          const code = tileCode(t);
          const tile = <Tile tile={t} size={size} highlight={marked.has(code)} decorative={!!onTileClick} />;
          return (
            <li key={i}>
              {onTileClick ? (
                <button
                  type="button"
                  className="tile-button"
                  aria-pressed={selected.includes(i)}
                  aria-label={`${tileName(t)}, position ${i + 1}`}
                  onClick={() => onTileClick(i, code)}
                >
                  {tile}
                </button>
              ) : (
                tile
              )}
            </li>
          );
        })}
      </ul>
      {winTile ? (
        <div className="win-group">
          {winLabel ? <span className="tile-caption">{winLabel}</span> : null}
          <ul className="tile-row win-tile" role="list" aria-label="Winning tile">
            <li><Tile tile={winTile} size={size} highlight /></li>
          </ul>
        </div>
      ) : null}
      {melds.map((m, i) => (
        <Meld key={i} meld={m} size={size} />
      ))}
    </div>
  );
}
