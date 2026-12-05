import { cn } from "@/lib/utils";

type SpinnerProps = {
  className?: string;
  label?: string;
};

// A small spinning circle that takes the surrounding text's color, for buttons and small areas
export function Spinner({ className, label = "Loading" }: SpinnerProps) {
  return (
    <span
      role="status"
      aria-label={label}
      className={cn(
        "inline-block size-4 shrink-0 animate-spin rounded-full border-2 border-current border-t-transparent",
        className,
      )}
    />
  );
}
