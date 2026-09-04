import Image from "next/image";
import { cn } from "@/lib/utils";

type PhotoPlateProps = {
  src?: string;
  alt?: string;
  /** CSS aspect-ratio, e.g. "1 / 1", "4 / 3". */
  ratio?: string;
  sizes?: string;
  className?: string;
  priority?: boolean;
  children?: React.ReactNode;
};

/** Photo surface with the system's 14px corner clipping and a neutral fallback. */
export function PhotoPlate({
  src,
  alt = "",
  ratio = "1 / 1",
  sizes = "(max-width: 768px) 100vw, 400px",
  className,
  priority,
  children,
}: PhotoPlateProps) {
  return (
    <div
      className={cn(
        "group/photo relative overflow-hidden rounded-lg bg-surface-strong",
        className,
      )}
      style={{ aspectRatio: ratio }}
    >
      {src ? (
        <Image
          src={src}
          alt={alt}
          fill
          sizes={sizes}
          priority={priority}
          className="object-cover transition-transform duration-500 ease-out group-hover/photo:scale-105"
        />
      ) : (
        <span className="absolute inset-0 grid place-items-center text-[13px] text-ink-muted-soft">
          Photo
        </span>
      )}
      {children}
    </div>
  );
}
