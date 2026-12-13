import type { ReactNode } from "react";

export function Panel({ children }: { children: ReactNode }) {
  return (
    <section className="rounded-md border border-line bg-panel p-4">
      {children}
    </section>
  );
}
