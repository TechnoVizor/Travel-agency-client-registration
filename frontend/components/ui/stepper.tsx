"use client";

import { Minus, Plus } from "lucide-react";

type StepperProps = {
  label: string;
  sublabel?: string;
  value: number;
  min?: number;
  max?: number;
  onChange: (value: number) => void;
  /** Brand-orange buttons instead of the neutral outline. */
  accent?: boolean;
};

export function Stepper({
  label,
  sublabel,
  value,
  min = 0,
  max = 16,
  onChange,
  accent = false,
}: StepperProps) {
  const clamp = (n: number) => Math.min(max, Math.max(min, n));

  const btn = `grid size-8 place-items-center rounded-full border transition-colors disabled:cursor-not-allowed disabled:opacity-40 ${
    accent
      ? "border-rausch text-rausch hover:bg-rausch hover:text-white"
      : "border-border-strong text-ink-muted hover:border-ink"
  }`;

  return (
    <div className="flex items-center justify-between py-2">
      <div>
        <div className="text-base font-semibold text-ink">{label}</div>
        {sublabel && <div className="text-sm text-ink-muted">{sublabel}</div>}
      </div>
      <div className="flex items-center gap-3">
        <button
          type="button"
          aria-label={`Decrease ${label}`}
          disabled={value <= min}
          onClick={() => onChange(clamp(value - 1))}
          className={btn}
        >
          <Minus className="size-3.5" />
        </button>
        <span className="min-w-5 text-center text-base text-ink">{value}</span>
        <button
          type="button"
          aria-label={`Increase ${label}`}
          disabled={value >= max}
          onClick={() => onChange(clamp(value + 1))}
          className={btn}
        >
          <Plus className="size-3.5" />
        </button>
      </div>
    </div>
  );
}
