import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { cn } from "@/lib/utils";

type FieldProps = React.ComponentProps<typeof Input> & {
  label: string;
  error?: string;
};

export function Field({ label, error, id, className, ...props }: FieldProps) {
  const fieldId = id ?? props.name;
  return (
    <div className="grid gap-1.5">
      <Label htmlFor={fieldId} className="text-[13px] text-ink-muted">
        {label}
      </Label>
      <Input
        id={fieldId}
        aria-invalid={error ? true : undefined}
        className={cn("h-12 rounded-sm border-hairline text-base", className)}
        {...props}
      />
      {error && <p className="text-sm text-destructive">{error}</p>}
    </div>
  );
}
