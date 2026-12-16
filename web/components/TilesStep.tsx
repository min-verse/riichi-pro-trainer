"use client";
import { useState } from "react";
import type { LessonStep } from "@/lib/api";
import { Inline } from "@/lib/markdown";
import { parseTiles, tileName } from "@/lib/tiles";
import { DiscardPile } from "./DiscardPile";
import { Hand } from "./Hand";

type TilesStepData = Extract<LessonStep, { type: "tiles" }>;

/**
 * A tile picture from a lesson: a hand (with melds) and/or a discard pile,
 * with its caption. If the lesson marks it interactive, each hand tile is a
 * button that announces the tile's name.
 */
export function TilesStep({ step }: { step: TilesStepData }) {
  const [picked, setPicked] = useState<number | null>(null);
  const hand = step.hand ?? "";
  const hasHand = hand !== "" || (step.melds?.length ?? 0) > 0;
  const tiles = hand ? parseTiles(hand) : [];

  return (
    <figure className="lesson-tiles">
      <div className="table">
        {hasHand ? (
          <Hand
            tiles={hand}
            melds={step.melds}
            highlight={step.highlight}
            label="Tiles in this example"
            {...(step.interactive
              ? { onTileClick: (i: number) => setPicked((p) => (p === i ? null : i)), selected: picked === null ? [] : [picked] }
              : {})}
          />
        ) : null}
        {step.discards ? <DiscardPile tiles={step.discards} highlight={step.highlight} label="Discards" /> : null}
      </div>
      <figcaption><Inline text={step.caption} /></figcaption>
      {step.interactive ? (
        <p className="muted" aria-live="polite">
          {picked === null ? "Tap a tile to hear its name." : `You chose: ${tileName(tiles[picked])}.`}
        </p>
      ) : null}
    </figure>
  );
}
