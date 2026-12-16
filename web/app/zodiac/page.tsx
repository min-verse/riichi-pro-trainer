import { Zodiac } from "@/components/Zodiac";

export const metadata = { title: "Yaku Zodiac · Riichi Pro Trainer" };

export default function Page() {
  return (
    <>
      <h1>Yaku Zodiac</h1>
      <p>Thirty-eight signs, one for each yaku. The rarer the hand, the shorter its season.</p>
      <Zodiac />
      <aside className="card" aria-label="Disclaimer">
        <p>
          <strong>Just for fun.</strong> This is a game built on riichi mahjong, not real astrology, and not advice of any kind.
        </p>
        <p className="muted">
          The city search and time zones run on your device, so the city’s name is never sent. To work out the signs, your date, time, UTC offset,
          and the city’s coordinates go to this app’s own server, and to no one else. The app does not save or log them.
        </p>
      </aside>
      <p className="muted">
        City data from <a href="https://www.geonames.org">GeoNames</a>, licensed{" "}
        <a href="https://creativecommons.org/licenses/by/4.0/">CC BY 4.0</a> (reduced to the columns this form needs).
      </p>
    </>
  );
}
