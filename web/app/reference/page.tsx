import { LICENSE, SHEETS, SOURCE_URL } from "@/lib/reference";

export const metadata = { title: "Cheat sheets · Riichi Pro Trainer" };

export default function Reference() {
  return (
    <>
      <h1>Cheat sheets</h1>
      <p>
        One-page sheets to keep open while you practice. Select an image to see it full size, where you can zoom in or save it.
      </p>
      <p className="muted">
        These sheets follow the EMA 2025 rules. This app follows the WRC 2025 rules, so a few details can differ. When a sheet and a lesson disagree, go with the lesson.
      </p>
      {SHEETS.map((s) => (
        <figure className="sheet" key={s.id} aria-labelledby={`${s.id}-title`}>
          <h2 id={`${s.id}-title`} className="h3">{s.title}</h2>
          <p>{s.use}</p>
          <a href={`/reference/${s.file}`} target="_blank" rel="noopener noreferrer" aria-label={`Open the ${s.title} full size (new tab)`}>
            {/* A plain img: these are fixed files, shown unmodified. Width and height stop the page jumping while it loads. */}
            <img src={`/reference/${s.file}`} alt={s.alt} width={s.width} height={s.height} loading="lazy" decoding="async" />
          </a>
          <figcaption className="credit">
            Based on EMA RCR 2025 rules. Creation: axellegeyre.com / zessx. Translation: zessx. {s.version}. From{" "}
            <a href={SOURCE_URL}>{SOURCE_URL.replace("https://", "")}</a>. Shown unmodified under{" "}
            <a href={LICENSE.url}>{LICENSE.name}</a>.
          </figcaption>
        </figure>
      ))}
    </>
  );
}
