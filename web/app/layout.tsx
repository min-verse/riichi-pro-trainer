import type { Metadata } from "next";
import Link from "next/link";
import { MainNav } from "@/components/MainNav";
import { ProgressProvider } from "@/components/ProgressProvider";
import { Logo } from "@/components/Logo";
import { ThemePicker } from "@/components/ThemePicker";
import { HeaderMenu } from "@/components/HeaderMenu";
import "@fontsource-variable/nunito/wght.css";
import "./globals.css";

export const metadata: Metadata = {
  title: "Riichi Pro Trainer",
  description: "Learn riichi mahjong from zero and train for the WRC pro exam.",
};

// Runs before first paint so a saved theme does not flash.
const themeScript = `try{var t=localStorage.getItem("theme");if(t)document.documentElement.dataset.theme=t}catch(e){}`;

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" suppressHydrationWarning>
      <head>
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <script dangerouslySetInnerHTML={{ __html: themeScript }} />
      </head>
      <body>
        <a className="skip-link" href="#main">Skip to content</a>
        <header className="site-header">
          <Link className="brand" href="/"><Logo />Riichi Pro Trainer</Link>
          <HeaderMenu>
            <MainNav />
            <ThemePicker />
          </HeaderMenu>
        </header>
        <ProgressProvider>
          <main id="main" tabIndex={-1}>{children}</main>
        </ProgressProvider>
      </body>
    </html>
  );
}
