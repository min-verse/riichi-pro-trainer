"use client";
import { useState } from "react";
import { Hand } from "./Hand";

/** Tap tiles to choose them. Keyboard users use Tab and Space or Enter. */
export function TapDemo() {
  const [picked, setPicked] = useState<number[]>([]);
  return (
    <>
      <div className="table">
        <Hand
          tiles="1123456789m4455p"
          label="Tap a tile"
          selected={picked}
          onTileClick={(i) => setPicked((p) => (p.includes(i) ? p.filter((x) => x !== i) : [...p, i]))}
        />
      </div>
      <p aria-live="polite">{picked.length === 0 ? "No tiles chosen." : `Chosen positions: ${picked.map((i) => i + 1).join(", ")}.`}</p>
    </>
  );
}
