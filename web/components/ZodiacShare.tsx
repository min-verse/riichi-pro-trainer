"use client";
import { useEffect, useState } from "react";
import { drawShareImage, shareText } from "@/lib/shareImage";
import type { Chart } from "@/lib/zodiac";

const FILE = "yaku-zodiac.png";

/** Preview of the share image, with download and (where supported) the system share sheet. */
export function ZodiacShare({ chart }: { chart: Chart }) {
  const [image, setImage] = useState<{ url: string; file: File }>();
  const [canShare, setCanShare] = useState(false);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let url = "";
    let stale = false;
    const draw = () =>
      drawShareImage(chart).then((blob) => {
        if (stale) return;
        URL.revokeObjectURL(url);
        url = URL.createObjectURL(blob);
        const file = new File([blob], FILE, { type: "image/png" });
        setImage({ url, file });
        setCanShare(!!navigator.canShare?.({ files: [file] }));
      }).catch(() => { if (!stale) setFailed(true); });
    draw();
    // Redraw when the theme changes, so the picture matches the page.
    const themes = new MutationObserver(draw);
    themes.observe(document.documentElement, { attributes: true, attributeFilter: ["data-theme"] });
    return () => {
      stale = true;
      themes.disconnect();
      URL.revokeObjectURL(url);
    };
  }, [chart]);

  if (failed) return <p className="muted">This browser could not draw the share image.</p>;
  if (!image) return <p className="muted">Drawing your share image…</p>;
  return (
    <figure className="sheet">
      <img src={image.url} width={1200} height={630} alt={shareText(chart)} />
      <figcaption>
        <p className="muted">The picture shows your signs only, not your birth date, time, or city.</p>
        <span className="row">
          <a className="btn" href={image.url} download={FILE}>Download image</a>
          {canShare && (
            <button type="button" className="btn secondary" onClick={() => {
              // Closing the share sheet rejects the promise; that is not an error.
              navigator.share({ files: [image.file], text: shareText(chart) }).catch(() => {});
            }}>Share…</button>
          )}
        </span>
      </figcaption>
    </figure>
  );
}
