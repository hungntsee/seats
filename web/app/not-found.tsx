import Link from "next/link";

/** For a URL that matches no route at all. An event id that matches no event
    is a different case, handled on the event page itself. */
export default function NotFound() {
  return (
    <div className="mx-auto flex min-h-dvh w-full max-w-[430px] flex-col justify-center px-4 text-center">
      <h1 className="text-[34px] font-bold leading-[1.12] tracking-[-0.022em]">Page not found</h1>
      <p className="mx-auto mt-3 max-w-[32ch] text-[15px] leading-[1.45] text-muted">
        We couldn&rsquo;t find anything at this address.
      </p>
      <Link
        href="/"
        className="press mx-auto mt-8 inline-flex min-h-[50px] w-full items-center justify-center rounded-[var(--radius-button)] bg-accent text-[17px] font-semibold text-on-accent"
      >
        Back to Seats
      </Link>
    </div>
  );
}
