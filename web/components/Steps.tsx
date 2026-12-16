import type { Step } from "@/lib/train";

/** A numbered working-out: each step has a title and a few lines. */
export function Steps({ steps, label }: { steps: Step[]; label: string }) {
  return (
    <section className="steps" aria-label={label}>
      {steps.map((s) => (
        <div key={s.title} className="step">
          <h3 className="h3">{s.title}</h3>
          <ul>{s.lines.map((l, i) => <li key={i}>{l}</li>)}</ul>
        </div>
      ))}
    </section>
  );
}
