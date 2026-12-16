import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { Markdown } from "./markdown";

const md = (t: string) => renderToStaticMarkup(<Markdown text={t} />);

test("paragraphs, bold, italic and code", () => {
  expect(md("A **bold** and *soft* and `345p` word.\n\nSecond.")).toBe(
    "<p>A <strong>bold</strong> and <em>soft</em> and <code>345p</code> word.</p><p>Second.</p>",
  );
});
test("lists", () => {
  expect(md("- one\n- **two**")).toBe("<ul><li>one</li><li><strong>two</strong></li></ul>");
});
test("never produces raw HTML from lesson text", () => {
  const h = md("<script>alert(1)</script> **x**");
  expect(h).not.toContain("<script>");
  expect(h).toContain("&lt;script&gt;");
});
