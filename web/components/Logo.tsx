/**
 * The brand mark shown beside the site name. PLACEHOLDER: replace the contents of this <svg> with the real
 * logo (see docs/BRANDING.md). Paint it with `currentColor` or `var(--accent)` and it follows every color
 * theme automatically. It is decorative (aria-hidden) because the site name next to it already says it.
 */
export function Logo({ size = 32 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true" focusable="false">
      <rect x="10" y="4" width="44" height="56" rx="10" fill="var(--tile-face)" stroke="var(--tile-edge)" strokeWidth="3" />
      <circle cx="32" cy="32" r="12" fill="none" stroke="var(--accent)" strokeWidth="5" />
      <circle cx="32" cy="32" r="4" fill="var(--ink-red)" />
    </svg>
  );
}
