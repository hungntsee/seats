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
        <header className="border-b border-line">
          <div className="mx-auto flex max-w-3xl items-baseline justify-between px-6 py-5">
            <Link href="/" className="text-lg font-semibold tracking-tight">
              Seats
            </Link>
            <span className="text-sm text-muted">Limited seats, with a waitlist</span>
          </div>
        </header>
        <main className="mx-auto max-w-3xl px-6 py-10">{children}</main>
        <footer className="mx-auto max-w-3xl px-6 pb-12 text-sm text-muted">
          Verification codes are sent by email. We never send links to click.
        </footer>
      </body>
    </html>
  );
}
