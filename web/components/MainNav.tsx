"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";

const LINKS = [
  { href: "/learn", label: "Learn" },
  { href: "/train", label: "Train" },
  { href: "/quiz", label: "Quiz" },
  { href: "/reference", label: "Cheat sheets" },
  { href: "/glossary", label: "Glossary" },
  { href: "/zodiac", label: "Zodiac" },
  { href: "/progress", label: "Progress" },
];

/** Main navigation. The link for the current section carries aria-current so screen readers announce it. */
export function MainNav() {
  const path = usePathname();
  return (
    <nav aria-label="Main">
      {LINKS.map((l) => {
        const here = path === l.href || path.startsWith(l.href + "/");
        return <Link key={l.href} href={l.href} aria-current={here ? "page" : undefined}>{l.label}</Link>;
      })}
    </nav>
  );
}
