import { cn } from "cn";
import { Skeleton } from "@/components/ui/skeleton";

// warm tint that reads on both off-white pages and white cards
export const skeletonTint = "bg-cream/60";

interface AccentCardListSkeletonProps {
  label: string;
  // color of the card's left edge, e.g. bg-tan or bg-mint
  accentClassName: string;
  // matches the real card's min height
  minHeightClassName: string;
  count?: number;
  className?: string;
  // extra classes for each card, e.g. a shadow the real card has
  cardClassName?: string;
}

// placeholder for lists of accent-edged cards (extracurriculars, schools)
export function AccentCardListSkeleton({
  label,
  accentClassName,
  minHeightClassName,
  count = 3,
  className,
  cardClassName,
}: AccentCardListSkeletonProps) {
  return (
    <div
      role="status"
      aria-label={label}
      className={cn("flex w-full flex-col gap-4", className)}
    >
      {Array.from({ length: count }, (_, i) => (
        <div
          key={i}
          className={cn(
            "relative flex items-center gap-4 overflow-hidden rounded-lg border border-cream bg-white py-6 pr-6 pl-8",
            minHeightClassName,
            cardClassName,
          )}
        >
          <span
            aria-hidden="true"
            className={cn("absolute inset-y-0 left-0 w-1.5", accentClassName)}
          />
          <Skeleton
            className={cn("size-11 shrink-0 rounded-lg", skeletonTint)}
          />
          <div className="flex min-w-0 flex-1 flex-col gap-3">
            <Skeleton className={cn("h-6 w-2/5", skeletonTint)} />
            <div className="flex gap-2">
              <Skeleton className={cn("h-5 w-20 rounded-full", skeletonTint)} />
              <Skeleton className={cn("h-5 w-24 rounded-full", skeletonTint)} />
              <Skeleton className={cn("h-5 w-16 rounded-full", skeletonTint)} />
            </div>
          </div>
        </div>
      ))}
    </div>
  );
}

interface RowListSkeletonProps {
  label: string;
  count?: number;
  // height and shape of each row
  rowClassName?: string;
  className?: string;
}

// stacked placeholder rows for pickers, search results and task lists
export function RowListSkeleton({
  label,
  count = 3,
  rowClassName = "h-9",
  className,
}: RowListSkeletonProps) {
  return (
    <div
      role="status"
      aria-label={label}
      className={cn("flex w-full flex-col gap-2", className)}
    >
      {Array.from({ length: count }, (_, i) => (
        <Skeleton
          key={i}
          className={cn("w-full", skeletonTint, rowClassName)}
        />
      ))}
    </div>
  );
}

interface FormSkeletonProps {
  label: string;
  fields?: number;
  className?: string;
}

// label + input placeholders followed by a submit button placeholder
export function FormSkeleton({
  label,
  fields = 4,
  className,
}: FormSkeletonProps) {
  return (
    <div
      role="status"
      aria-label={label}
      className={cn("flex w-full flex-col gap-6", className)}
    >
      {Array.from({ length: fields }, (_, i) => (
        <div key={i} className="flex flex-col gap-2">
          <Skeleton className={cn("h-4 w-28", skeletonTint)} />
          <Skeleton className={cn("h-10 w-full rounded-lg", skeletonTint)} />
        </div>
      ))}
      <Skeleton className={cn("h-10 w-32 self-end rounded-lg", skeletonTint)} />
    </div>
  );
}

// inline placeholder for a heading or stat number (so it never flashes 0); a span so it fits inside <h1>/<p>/<dd>
export function InlineSkeleton({ className }: { className?: string }) {
  return (
    <>
      <span
        aria-hidden="true"
        className={cn(
          "inline-block h-8 w-10 animate-pulse rounded-md align-middle",
          skeletonTint,
          className,
        )}
      />
      <span className="sr-only">Loading</span>
    </>
  );
}
