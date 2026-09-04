import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";

export function CtaBand() {
  return (
    <section className="mt-16 bg-surface-soft">
      <div className="mx-auto flex max-w-[1280px] flex-wrap items-center justify-between gap-8 px-5 py-16 md:px-10 lg:px-20">
        <div>
          <h2 className="mb-1 text-2xl font-bold tracking-tight text-ink">
            Ready to plan your next trip?
          </h2>
          <p className="text-ink-muted">
            Create an account to save trips, get itineraries, and book faster.
          </p>
        </div>
        <Link href="/register" className={cn(buttonVariants({ size: "cta" }))}>
          Create your account
        </Link>
      </div>
    </section>
  );
}
