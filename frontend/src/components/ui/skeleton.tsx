import { cn } from "cn";

// Single source of truth for placeholder color so every loading state matches.
export const skeletonColor = "bg-cream/60";

function Skeleton({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="skeleton"
      className={cn("animate-pulse rounded-md", skeletonColor, className)}
      {...props}
    />
  );
}

export { Skeleton };
