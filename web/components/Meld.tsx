import { Tile, type TileSize } from "./Tile";
import { parseTiles, tileName, type MeldData } from "@/lib/tiles";

/** Short text shown under the tiles. */
const SHORT: Record<MeldData["type"], string> = {
  chi: "Chi",
  pon: "Pon",
  minkan: "Kan",
  ankan: "Closed kan",
  shouminkan: "Kan",
};

const KIND: Record<MeldData["type"], string> = {
  chi: "Chi (called sequence)",
  pon: "Pon (called triplet)",
  minkan: "Open quad",
  ankan: "Concealed quad",
  shouminkan: "Added quad",
};

/** Index of the tile placed sideways: the one taken from another player. */
function calledIndex(m: MeldData, n: number): number {
  switch (m.called_from ?? "left") {
    case "left":
      return 0;
    case "across":
      return Math.min(1, n - 1);
    default:
      return n - 1;
  }
}

/**
 * One declared group. The called tile lies sideways, on the side of the
 * player it came from. A concealed quad shows its outer tiles face down. An
 * added quad (shouminkan) stacks the fourth tile sideways on the called one.
 */
export function Meld({ meld, size = "md" }: { meld: MeldData; size?: TileSize }) {
  const tiles = parseTiles(meld.tiles);
  const side = meld.type === "ankan" ? -1 : calledIndex(meld, tiles.length);
  const from = meld.called_from && meld.type !== "ankan" ? `, called from the ${meld.called_from}` : "";
  const label = `${KIND[meld.type]}: ${tiles.map(tileName).join(", ")}${from}`;

  const cells = tiles.map((t, i) => {
    if (meld.type === "shouminkan" && i === side) {
      // The sideways tile and the added tile lie one above the other.
      return (
        <li key={i} className="meld-stack">
          <Tile tile={t} size={size} sideways />
          <Tile tile={tiles[tiles.length - 1]} size={size} sideways />
        </li>
      );
    }
    if (meld.type === "shouminkan" && i === tiles.length - 1) return null;
    return (
      <li key={i}>
        <Tile tile={t} size={size} sideways={i === side} faceDown={meld.type === "ankan" && (i === 0 || i === 3)} />
      </li>
    );
  });

  return (
    <div className="meld-group">
      <ul className="tile-row meld" role="list" aria-label={label}>
        {cells}
      </ul>
      {/* The list above already has a full accessible name, so the visible label is hidden from screen readers. */}
      <span className="meld-label" aria-hidden="true">{SHORT[meld.type]}</span>
    </div>
  );
}
