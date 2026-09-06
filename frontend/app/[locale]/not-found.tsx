import Link from "next/link";
import { AuroraGrain } from "@/components/ui/aurora-grain";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";

export default function NotFound() {
  return (
    <section
      className="relative flex flex-col items-center justify-center overflow-hidden bg-ink px-6 py-24 text-center"
      style={{ minHeight: "calc(100dvh - 4rem)" }}
    >
      <AuroraGrain />
      <div className="relative z-10 flex flex-col items-center gap-6">
        <p
          className="font-mono text-xs text-white/40"
          style={{ letterSpacing: "0.2em" }}
        >
          404
        </p>
        <h1 className="tracking-display max-w-2xl text-4xl font-bold text-balance text-white md:text-6xl">
          Lost your way?
        </h1>
        <p className="max-w-sm text-sm text-white/60 md:text-base">
          This page wandered off the map. Head back and pick up the trail.
        </p>
        <Link
          href="/"
          className={cn(
            buttonVariants({ size: "pill" }),
            "bg-white text-ink shadow-float hover:bg-white/90",
          )}
        >
          Back home
        </Link>
      </div>
    </section>
  );
}
