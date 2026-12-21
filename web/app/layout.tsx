import type { Metadata, Viewport } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Seats",
  description: "Event signups with limited seats, a verified email and an automatic waitlist.",
};

export const viewport: Viewport = {
  // The attendee side is designed at 390px; this keeps a phone from zooming
  // out of it, and the theme colour matches the grouped background so the
  // browser chrome blends into the page.
  width: "device-width",
  initialScale: 1,
  themeColor: [
    { media: "(prefers-color-scheme: light)", color: "#f2f2f7" },
    { media: "(prefers-color-scheme: dark)", color: "#000000" },
  ],
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  // No chrome here: the organiser's side and the attendee's side have
  // different nav bars, and each screen renders its own.
  return (
    <html lang="en">
      <body className="min-h-dvh bg-bg antialiased">{children}</body>
    </html>
  );
}
