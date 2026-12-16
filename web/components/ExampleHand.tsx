import { parseTiles, tileCode, tileName } from "@/lib/tiles";
import type { Example } from "@/lib/zodiac";
import { Meld } from "./Meld";
import { Tile } from "./Tile";

const names = (tiles: string) => parseTiles(tiles).map(tileName).join(", ");

/**
 * A sign's example hand. Tiles the yaku needs are drawn in full; the rest are
 * greyed out. Groups fade in one after another, starting at `delay` ms.
 */
export function ExampleHand({ name, example, delay = 0 }: { name: string; example: Example; delay?: number }) {
  // The winning tile to ring: the last copy among the tiles still in hand.
  const winGroup = example.show_win
    ? example.groups.findLastIndex((g) => !g.meld && parseTiles(g.tiles).some((t) => tileCode(t) === example.win))
    : -1;
  const greyed = example.groups.some((g) => !g.key);
  return (
    <figure className="example-hand">
      <div className="example-groups" role="group" aria-label={`Example hand for ${name}`}>
        {example.groups.map((g, i) => {
          const style = { animationDelay: `${delay + i * 70}ms` };
          if (g.meld) {
            return (
              <div key={i} className={`example-group${g.key ? "" : " dim"}`} style={style}>
                {!g.key && <span className="sr-only">Greyed out:</span>}
                <Meld meld={{ type: g.meld, tiles: g.tiles }} size="sm" />
              </div>
            );
          }
          const tiles = parseTiles(g.tiles);
          const win = i === winGroup ? tiles.map(tileCode).lastIndexOf(example.win) : -1;
          return (
            <ul key={i} className="tile-row example-group" role="list" style={style} aria-label={`${g.key ? "" : "Greyed out: "}${names(g.tiles)}`}>
              {tiles.map((t, j) => (
                <li key={j} className={g.key || j === win ? undefined : "dim"}>
                  <Tile tile={t} size="sm" highlight={j === win} />
                </li>
              ))}
            </ul>
          );
        })}
      </div>
      <figcaption className="muted zodiac-meta">
        {example.note}
        {example.show_win && <> The ringed tile is the winning one ({names(example.win)}).</>}
        {greyed && !example.show_win && " Greyed tiles are not part of the yaku."}
      </figcaption>
    </figure>
  );
}
