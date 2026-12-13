import type { ReactNode } from "react";

export function Panel({
  children,
  label,
}: {
  children: ReactNode;
  label?: string;
}) {
  return (
    <section
      aria-label={label}
      className="rounded-md border border-line bg-panel p-4"
    >
      {children}
    </section>
  );
}
