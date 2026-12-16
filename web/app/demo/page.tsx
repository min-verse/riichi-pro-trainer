import { DiscardPile } from "@/components/DiscardPile";
import { Hand } from "@/components/Hand";
import { Meld } from "@/components/Meld";
import { Tile } from "@/components/Tile";
import { DrillDemo } from "@/components/DrillDemo";
import { TapDemo } from "@/components/TapDemo";

// A developer gallery: not linked from the site and hidden from search engines.
export const metadata = { title: "Tile demo · Riichi Pro Trainer", robots: { index: false, follow: false } };

const ALL = ["123456789m", "123456789p", "123456789s", "1234567z"];

export default function Demo() {
  return (
    <>
      <h1>Tile components</h1>
      <p className="muted">Original artwork, drawn as SVG. Every tile has an accessible name such as “3 of bamboo”.</p>

      <section className="card" aria-labelledby="all">
        <h2 id="all">All 34 tiles</h2>
        <div className="table">
          {ALL.map((row) => (
            <Hand key={row} tiles={row} size="md" label={`Tiles ${row}`} />
          ))}
        </div>
      </section>

      <section className="card" aria-labelledby="hand">
        <h2 id="hand">Hand with melds</h2>
        <div className="table">
          <Hand
            tiles="23455m"
            winTile="6p"
            highlight="5m"
            melds={[
              { type: "chi", tiles: "123s", called_from: "left" },
              { type: "pon", tiles: "777p", called_from: "across" },
              { type: "minkan", tiles: "5555z", called_from: "right" },
              { type: "ankan", tiles: "9999m" },
              { type: "shouminkan", tiles: "2222s", called_from: "across" },
            ]}
            label="Example hand"
          />
        </div>
        <p className="muted">Called tiles lie sideways on the side of the player they came from. A concealed quad shows its outer tiles face down.</p>
      </section>

      <section className="card" aria-labelledby="discards">
        <h2 id="discards">Discard pile</h2>
        <div className="table">
          <DiscardPile tiles="9m1z3p4p8s2z7s6p5s1m9p4z7z" riichiIndex={5} label="East's discards" />
        </div>
        <p className="muted">The sideways tile is the riichi declaration.</p>
      </section>

      <section className="card" aria-labelledby="states">
        <h2 id="states">Sizes and states</h2>
        <div className="row">
          <figure className="tile-figure"><Tile tile="5p" size="sm" /><figcaption>small</figcaption></figure>
          <figure className="tile-figure"><Tile tile="5p" size="md" /><figcaption>medium</figcaption></figure>
          <figure className="tile-figure"><Tile tile="5p" size="lg" /><figcaption>large</figcaption></figure>
          <figure className="tile-figure"><Tile tile="5p" size="md" highlight /><figcaption>highlighted</figcaption></figure>
          <figure className="tile-figure"><Tile tile="5p" size="md" sideways /><figcaption>sideways</figcaption></figure>
          <figure className="tile-figure"><Tile tile="5p" size="md" faceDown /><figcaption>face down</figcaption></figure>
          <figure className="tile-figure"><Tile tile="0s" size="md" /><figcaption>red five</figcaption></figure>
        </div>
      </section>

      <section className="card" aria-labelledby="tap">
        <h2 id="tap">Interactive tiles</h2>
        <TapDemo />
      </section>

      <DrillDemo />
    </>
  );
}
