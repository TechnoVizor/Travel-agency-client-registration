import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";

export function CtaBand() {
  return (
    <section className="relative mt-16 overflow-hidden bg-ink">
      <div className="pointer-events-none absolute inset-0 bg-gradient-to-br from-rausch/90 via-rausch to-rausch-active" />
      <div className="relative flex flex-col items-center gap-6 px-5 py-20 text-center md:px-10 lg:px-20">
        <h2 className="max-w-xl text-3xl font-bold tracking-tight text-white md:text-4xl">
          Your next trip is one click away
        </h2>
        <p className="max-w-md text-white/85">
          Create a free account to save trips and book faster, or jump
          straight into browsing the full catalogue.
        </p>
        <div className="flex flex-wrap items-center justify-center gap-3">
          <Link
            href="/register"
            className={cn(
              buttonVariants({ size: "cta" }),
              "bg-white text-rausch hover:bg-white/90",
            )}
          >
            Create your account
          </Link>
          <Link
            href="/destinations"
            className={cn(
              buttonVariants({ variant: "outline", size: "cta" }),
              "border-white/60 bg-transparent text-white hover:bg-white/10",
            )}
          >
            Find your tour
          </Link>
        </div>
      </div>
    </section>
  );
}
