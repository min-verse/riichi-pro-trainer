import { Zodiac } from "@/components/Zodiac";

export const metadata = { title: "Yaku Zodiac · Riichi Pro Trainer" };

export default function Page() {
  return (
    <>
      <h1>Yaku Zodiac</h1>
      <p>Thirty-eight signs, one for each yaku. The rarer the hand, the shorter its season.</p>
      <aside className="card" aria-label="Disclaimer">
        <p>
          <strong>Just for fun.</strong> This is a game built on riichi mahjong, not real astrology, and not advice of any kind.
        </p>
        <p className="muted">
          Your birth details are sent to this app’s server only to work out the signs. They are not saved or logged, here or in your browser.
        </p>
      </aside>
      <Zodiac />
    </>
  );
}
