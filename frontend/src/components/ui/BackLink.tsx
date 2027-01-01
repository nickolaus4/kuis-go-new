import Link from "next/link";

export function BackLink({ href, label }: { href: string; label: string }) {
  const text = `← ${label}`;
  return (
    <Link
      href={href}
      aria-label={text}
      className="inline-flex min-h-11 items-center rounded-md font-semibold text-primary-700 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600"
    >
      {text}
    </Link>
  );
}
