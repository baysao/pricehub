"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

export type NavItem = { href: string; label: string };

export default function NavLinks({ items, label }: { items: NavItem[]; label: string }) {
  const pathname = usePathname();
  return (
    <nav aria-label={label}>
      <ul className="flex flex-wrap gap-gapSection lg:flex-col">
        {items.map((item) => {
          const current = pathname === item.href;
          return (
            <li key={item.href} className={current ? "flex flex-col gap-1" : "flex flex-col gap-1"}>
              <Link
                href={item.href}
                aria-current={current ? "page" : undefined}
                className={
                  current
                    ? "text-ink focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ink"
                    : "text-mutedLight hover:text-ink focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ink"
                }
              >
                {item.label}
              </Link>
              {current ? <span aria-hidden="true" className="block h-0.5 w-stripeBarWidth bg-ink" /> : null}
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
