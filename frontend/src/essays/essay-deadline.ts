import type { EssayPrompt, GlobalCollege } from "../api/models";
import { formatDate } from "../college/utils/shared";

// Resolves the ISO deadline for an essay's prompt: prefer the prompt's own
// due date; otherwise, for a college-scoped prompt, the earliest deadline
// among the cycles it applies to. Undefined when nothing resolves (e.g. a
// rolling-only prompt with no due date of its own).
export function resolveEssayDeadline(
  prompt: EssayPrompt | undefined,
  college: GlobalCollege | undefined,
): string | undefined {
  if (!prompt) return undefined;
  if (prompt.due_date) return prompt.due_date;

  const appliesTo = prompt.applies_to ?? [];
  const deadlines = (college?.cycles ?? [])
    .filter((cycle) => appliesTo.includes(cycle.cycle))
    .map((cycle) => cycle.deadline)
    .filter((deadline): deadline is string => !!deadline);

  if (deadlines.length === 0) return undefined;
  return deadlines.reduce((earliest, current) =>
    new Date(current) < new Date(earliest) ? current : earliest,
  );
}

export function essayDeadlineLabel(
  prompt: EssayPrompt | undefined,
  college: GlobalCollege | undefined,
): string | undefined {
  const deadline = resolveEssayDeadline(prompt, college);
  return deadline ? formatDate(deadline) : undefined;
}
