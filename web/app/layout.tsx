import type { Metadata } from "next";
import Link from "next/link";
import "./globals.css";

export const metadata: Metadata = {
  title: "Seats",
  description: "Event signups with limited seats, a verified email and an automatic waitlist.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body className="min-h-dvh antialiased">
        {/* A bar that floats over the content rather than boxing it in. */}
        <header className="material sticky top-0 z-10 border-b border-line">
          <div className="mx-auto flex h-14 max-w-3xl items-center justify-between px-5">
            <Link href="/" className="press text-[17px] font-semibold tracking-[-0.01em]">
              Seats
            </Link>
            <span className="text-[13px] text-muted">Limited seats, with a waitlist</span>
          </div>
        </header>
        <main className="mx-auto max-w-3xl px-5 py-10">{children}</main>
        <footer className="mx-auto max-w-3xl px-5 pb-14 text-[13px] text-faint">
          Verification codes are sent by email. We never send links to click.
        </footer>
      </body>
    </html>
  );
}
