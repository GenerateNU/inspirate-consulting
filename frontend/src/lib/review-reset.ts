// The replenish job runs once a day, so a reset that is already due lands on
// its next run rather than at the exact time.
export function reviewResetLabel(nextReplenishAt?: string, now = new Date()) {
  if (!nextReplenishAt) return null;

  const resetAt = new Date(nextReplenishAt);
  if (resetAt <= now) return "soon";

  return resetAt.toLocaleDateString(undefined, {
    month: "short",
    day: "numeric",
  });
}
