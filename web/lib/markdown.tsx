// A very small Markdown reader for lesson text. Lessons use only paragraphs,
// **bold**, *italic*, `code` and "- " lists, so that is all this handles.
// It builds React elements (never raw HTML), so lesson text cannot inject markup.
import type { ReactNode } from "react";

const INLINE = /(\*\*[^*]+\*\*|`[^`]+`|\*[^*\s][^*]*\*)/g;

export function Inline({ text }: { text: string }) {
  const out: ReactNode[] = [];
  text.split(INLINE).forEach((part, i) => {
    if (part.startsWith("**") && part.endsWith("**") && part.length > 4) out.push(<strong key={i}>{part.slice(2, -2)}</strong>);
    else if (part.startsWith("`") && part.endsWith("`") && part.length > 2) out.push(<code key={i}>{part.slice(1, -1)}</code>);
    else if (part.startsWith("*") && part.endsWith("*") && part.length > 2) out.push(<em key={i}>{part.slice(1, -1)}</em>);
    else if (part) out.push(part);
  });
  return <>{out}</>;
}

export function Markdown({ text }: { text: string }) {
  const blocks = text.split(/\n{2,}/).map((b) => b.trim()).filter(Boolean);
  return (
    <>
      {blocks.map((block, i) => {
        const lines = block.split("\n");
        if (lines.every((l) => /^\s*[-*] /.test(l))) {
          return (
            <ul key={i}>
              {lines.map((l, j) => <li key={j}><Inline text={l.replace(/^\s*[-*] /, "")} /></li>)}
            </ul>
          );
        }
        return <p key={i}><Inline text={lines.join(" ")} /></p>;
      })}
    </>
  );
}
