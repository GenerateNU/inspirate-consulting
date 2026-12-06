import { useState, type ReactNode } from "react";
import { useQueries, useQueryClient } from "@tanstack/react-query";
import { cn } from "cn";
import {
  ChevronDown,
  Clock,
  ExternalLink,
  Folder,
  FolderOpen,
  GraduationCap,
  MessageSquareText,
} from "lucide-react";

import type { ApiError } from "../api/client";
import {
  getGetEssayReviewStatusQueryOptions,
  getGetEssayStatusSummaryQueryKey,
  getGetEssaysFromStudentQueryKey,
  getGetGlobalCollegeQueryOptions,
  useGetGlobalCollege,
  useUpdateEssayStatus,
} from "../api/endpoints";
import {
  UpdateStatusBodyStatus,
  type EssayGroups,
  type EssayReviewStatus,
  type EssayPrompt,
  type GlobalCollege,
  type Essays,
} from "../api/models";
import calendarIcon from "@/assets/college/calendar.svg";
import chevronDownIcon from "@/assets/college/chevron-down.svg";
import essayFileIcon from "@/assets/college/essay-file.svg";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { InlineSkeleton } from "@/components/loading-skeletons";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
  collapsibleAnimationClassName,
} from "@/components/ui/collapsible";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { ErrorMessage } from "@/components/ui/error-message";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Progress } from "@/components/ui/progress";
import Tag, { type TagTone } from "../college/utils/components/tag";
import { cycleDateLabel, cycleLabel, findCycle } from "../college/utils/shared";
import { celebrateCompletion } from "./celebrate";
import { invalidateTaskQueries } from "@/task/invalidate-task-queries";
import { essayDeadlineLabel } from "./essay-deadline";
import type { PromptMap } from "./use-essay-prompts";

export type ReviewMap = Record<string, EssayReviewStatus | undefined>;

export function useReviewStatuses(essays: Essays[]) {
  const results = useQueries({
    queries: essays.map((essay) =>
      getGetEssayReviewStatusQueryOptions(essay.id),
    ),
  });

  const reviews: ReviewMap = {};
  essays.forEach((essay, i) => {
    reviews[essay.id] = results[i]?.data;
  });
  const error = results.find(
    (r) => r.error && (r.error as ApiError).status !== 404,
  )?.error;

  return { reviews, error };
}

// Review state comes only from the review ledger; essays.status is not used
export const isReviewOpen = (review?: EssayReviewStatus) =>
  review?.status === "open";

export const needsReview = (essay: Essays, review?: EssayReviewStatus) =>
  isReviewOpen(review) || essay.status === UpdateStatusBodyStatus.in_review;

export const isReviewCompleted = (review?: EssayReviewStatus) =>
  review?.status === "completed";

export function StatGrid({
  stats,
  loading = false,
}: {
  stats: {
    label: string;
    value: number;
    highlight?: boolean;
    detail?: string;
  }[];
  loading?: boolean;
}) {
  return (
    <dl
      className={`grid grid-cols-2 gap-4 ${
        stats.length > 4 ? "sm:grid-cols-3 lg:grid-cols-5" : "sm:grid-cols-4"
      }`}
    >
      {stats.map(({ label, value, highlight, detail }) => (
        <Card key={label} className="gap-2 p-4">
          <dt
            className={`text-xs font-semibold tracking-wide uppercase ${
              highlight && value > 0
                ? "text-destructive"
                : "text-muted-foreground"
            }`}
          >
            {label}
          </dt>
          <dd className="text-3xl font-semibold">
            {loading ? <InlineSkeleton className="h-9" /> : value}
          </dd>
          {detail && (
            <dd className="text-xs text-muted-foreground">{detail}</dd>
          )}
        </Card>
      ))}
    </dl>
  );
}

// Full college records (needed for cycle-based deadline resolution), keyed by id.
export function useColleges(collegeIds: number[]) {
  const results = useQueries({
    queries: collegeIds.map((id) => getGetGlobalCollegeQueryOptions(id)),
  });
  const colleges: Record<number, GlobalCollege> = {};
  collegeIds.forEach((id, i) => {
    const college = results[i]?.data;
    if (college) colleges[id] = college;
  });
  return colleges;
}

// The first failed college lookup, so pages can say why names show as "College #12".
export function useCollegesError(collegeIds: number[]) {
  const results = useQueries({
    queries: collegeIds.map((id) => getGetGlobalCollegeQueryOptions(id)),
  });
  return results.find((r) => r.error)?.error ?? null;
}

export function useCollegeNames(collegeIds: number[]) {
  const colleges = useColleges(collegeIds);
  return Object.fromEntries(
    collegeIds.map((id) => [id, colleges[id]?.school_name ?? `College #${id}`]),
  );
}

function EssaySection({
  icon,
  openIcon = icon,
  title,
  count,
  meta,
  flagged = false,
  children,
}: {
  icon: ReactNode;
  openIcon?: ReactNode;
  title: string;
  count: number;
  meta?: ReactNode;
  flagged?: boolean;
  children: ReactNode;
}) {
  const [open, setOpen] = useState(false);

  return (
    <Collapsible open={open} onOpenChange={setOpen} asChild>
      <div className="overflow-hidden rounded-md border border-cream">
        <CollapsibleTrigger className="relative flex w-full cursor-pointer flex-wrap items-center justify-between gap-2 bg-lightest-green py-3 pr-4 pl-5 text-left hover:bg-accent">
          {flagged && (
            <span
              aria-hidden="true"
              className="absolute top-0 bottom-0 left-0 w-1.5 bg-destructive"
            />
          )}
          <h3 className="flex items-center gap-2 text-lg font-medium">
            {open ? openIcon : icon}
            {title}
          </h3>
          <div className="flex items-center gap-3 text-xs font-semibold tracking-wide text-muted-foreground uppercase">
            {meta}
            <span>
              {count} {count === 1 ? "essay" : "essays"}
            </span>
            <ChevronDown
              className={cn(
                "size-5 transition-transform duration-250 ease-in-out motion-reduce:transition-none",
                open && "rotate-180",
              )}
              aria-hidden
            />
          </div>
        </CollapsibleTrigger>
        <CollapsibleContent className={collapsibleAnimationClassName}>
          <div className="flex flex-col gap-3 p-4">{children}</div>
        </CollapsibleContent>
      </div>
    </Collapsible>
  );
}

function CollegeSection({
  collegeId,
  applicationType,
  essays,
  flagged,
  renderCard,
}: {
  collegeId: number;
  applicationType?: string;
  essays: Essays[];
  flagged: boolean;
  renderCard: (essay: Essays) => ReactNode;
}) {
  const { data: college } = useGetGlobalCollege(collegeId);
  const cycle = applicationType
    ? findCycle(college, applicationType)
    : undefined;

  return (
    <EssaySection
      icon={<GraduationCap className="size-5" aria-hidden />}
      title={college?.school_name ?? `College #${collegeId}`}
      count={essays.length}
      flagged={flagged}
      meta={
        <>
          {applicationType && (
            <Badge variant="outline">{cycleLabel(applicationType)}</Badge>
          )}
          {cycle && <span>Due: {cycleDateLabel(cycle)}</span>}
        </>
      }
    >
      <TodoAndCompleted essays={essays} renderCard={renderCard} />
    </EssaySection>
  );
}

export function ReviewFeedback({
  feedback,
  givenAt,
}: {
  feedback: string;
  givenAt?: Date;
}) {
  return (
    <div className="flex flex-col gap-1.5 rounded-md bg-lightest-green/60 p-3">
      <p className="flex flex-wrap items-center gap-x-1.5 text-xs font-medium text-dark-green">
        <MessageSquareText className="size-3.5" aria-hidden />
        Review feedback
        {givenAt && (
          <time
            dateTime={givenAt.toISOString()}
            className="font-normal text-dark-greyish-brown"
          >
            {givenAt.toLocaleDateString(undefined, {
              month: "short",
              day: "numeric",
              year: "numeric",
            })}
          </time>
        )}
      </p>
      <p className="text-sm whitespace-pre-wrap text-dark-greyish-brown">
        {feedback}
      </p>
    </div>
  );
}

const relativeTime = new Intl.RelativeTimeFormat(undefined, {
  numeric: "auto",
});
const timeUnits: [Intl.RelativeTimeFormatUnit, number][] = [
  ["year", 365 * 24 * 60 * 60],
  ["month", 30 * 24 * 60 * 60],
  ["week", 7 * 24 * 60 * 60],
  ["day", 24 * 60 * 60],
  ["hour", 60 * 60],
  ["minute", 60],
];

// "2 days ago", "yesterday", "just now" etc
function timeAgo(date: Date) {
  const seconds = (date.getTime() - Date.now()) / 1000;
  for (const [unit, size] of timeUnits) {
    if (Math.abs(seconds) >= size) {
      return relativeTime.format(Math.trunc(seconds / size), unit);
    }
  }
  return "just now";
}

// how long ago a review was asked for; hover for the exact time
export function RequestedAt({ review }: { review: EssayReviewStatus }) {
  const requested = new Date(review.requested_at);
  return (
    <time
      dateTime={review.requested_at}
      title={requested.toLocaleString()}
      className="flex items-center gap-1 text-xs text-muted-foreground"
    >
      <Clock className="size-3.5" aria-hidden />
      Requested {timeAgo(requested)}
    </time>
  );
}

// splits a list of essays into a "To Do" block and a "Completed" block,
// each only rendered when it has something in it
function TodoAndCompleted({
  essays,
  renderCard,
}: {
  essays: Essays[];
  renderCard: (essay: Essays) => ReactNode;
}) {
  const todo = essays.filter(
    (e) => e.status !== UpdateStatusBodyStatus.completed,
  );
  const completed = essays.filter(
    (e) => e.status === UpdateStatusBodyStatus.completed,
  );

  if (essays.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">No essays available.</p>
    );
  }

  return (
    <>
      {todo.length > 0 && (
        <div className="flex flex-col gap-3">
          <span className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
            To Do
          </span>
          <ul className="flex flex-col gap-3">{todo.map(renderCard)}</ul>
        </div>
      )}
      {completed.length > 0 && (
        <div className="flex flex-col gap-3">
          <span className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
            Completed
          </span>
          <ul className="flex flex-col gap-3">{completed.map(renderCard)}</ul>
        </div>
      )}
    </>
  );
}

// groups essays by student-created folder, "Other essays" for the rest
function groupByEssayGroup(
  essays: Essays[],
  groups: EssayGroups[],
  // a folder stays visible even with no essays yet - but not when a filter
  // has narrowed the page down to essays the folder doesn't have any of
  showEmpty: boolean,
) {
  const groupIds = new Set(groups.map((g) => g.id));
  const sections = groups
    .map((group) => ({
      id: group.id,
      name: group.name,
      essays: essays.filter((e) => e.essay_group_id === group.id),
    }))
    .filter((section) => showEmpty || section.essays.length > 0);

  const ungrouped = essays.filter(
    (e) => !e.essay_group_id || !groupIds.has(e.essay_group_id),
  );
  if (ungrouped.length > 0) {
    sections.push({ id: "ungrouped", name: "Other essays", essays: ungrouped });
  }
  return sections;
}

// no "archive" option here - archived essays don't show up on this page at all
const statusOptions: { value: string; label: string; tone: TagTone }[] = [
  {
    value: UpdateStatusBodyStatus.not_started,
    label: "Not Started",
    tone: "grey",
  },
  { value: UpdateStatusBodyStatus.drafting, label: "Drafting", tone: "yellow" },
  {
    value: UpdateStatusBodyStatus.in_review,
    label: "Needs Review",
    tone: "blue",
  },
  {
    value: UpdateStatusBodyStatus.completed,
    label: "Completed",
    tone: "green",
  },
];

const statusTone = (status: string): TagTone =>
  statusOptions.find((o) => o.value === status)?.tone ?? "grey";

const statusLabel = (status: string): string =>
  statusOptions.find((o) => o.value === status)?.label ?? status;

function StatusDropdown({ essay }: { essay: Essays }) {
  const update = useUpdateEssayStatus();
  const queryClient = useQueryClient();
  // shown right away while the save is in flight; cleared once the essays refetch
  const [draftStatus, setDraftStatus] = useState<string | null>(null);
  const shownStatus = draftStatus ?? essay.status;

  const onChange = (status: string) => {
    setDraftStatus(status);
    update.mutate(
      { essayId: essay.id, data: { status: status as UpdateStatusBodyStatus } },
      {
        onSuccess: async () => {
          if (status === UpdateStatusBodyStatus.completed) {
            celebrateCompletion();
          }
          void queryClient.invalidateQueries({
            queryKey: getGetEssayStatusSummaryQueryKey(essay.student_id),
          });
          // the backend completes or reopens the essay's tasks to match
          void invalidateTaskQueries(queryClient);
          await queryClient.invalidateQueries({
            queryKey: getGetEssaysFromStudentQueryKey(essay.student_id),
          });
          setDraftStatus(null);
        },
        onError: () => setDraftStatus(null),
      },
    );
  };

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild disabled={update.isPending}>
          <button
            type="button"
            data-slot="status-trigger"
            className="flex items-center gap-1.5 rounded-full disabled:cursor-not-allowed disabled:opacity-60"
          >
            <Tag tone={statusTone(shownStatus)}>{statusLabel(shownStatus)}</Tag>
            <img src={chevronDownIcon} alt="" width={16} height={16} />
          </button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" className="font-host">
          <DropdownMenuRadioGroup value={shownStatus} onValueChange={onChange}>
            {statusOptions.map((option) => (
              <DropdownMenuRadioItem key={option.value} value={option.value}>
                {option.label}
              </DropdownMenuRadioItem>
            ))}
          </DropdownMenuRadioGroup>
        </DropdownMenuContent>
      </DropdownMenu>
      <ErrorMessage
        error={update.error}
        prefix="Couldn't change the status"
        size="xs"
      />
    </>
  );
}

function RequestReviewControl({
  essay,
  review,
  balance,
  onRequestReview,
  requesting,
}: {
  essay: Essays;
  review: EssayReviewStatus | undefined;
  balance: number | undefined;
  onRequestReview: (essay: Essays) => void;
  requesting: boolean;
}) {
  const [confirming, setConfirming] = useState(false);

  if (isReviewOpen(review)) {
    return (
      <Button variant="secondary" disabled>
        Review Requested
      </Button>
    );
  }
  // a completed review doesn't block requesting a new one - it's just shown
  // alongside the button as a record of the last pass
  return (
    <div className="flex items-center gap-2">
      {isReviewCompleted(review) && <Tag tone="green">Review completed</Tag>}
      <Button
        variant="secondary"
        disabled={requesting || balance === 0}
        title={balance === 0 ? "No review credits left" : ""}
        onClick={() => setConfirming(true)}
      >
        Request Review{balance != null && ` (${balance})`}
      </Button>
      <ConfirmDialog
        open={confirming}
        onOpenChange={setConfirming}
        title="Request a review?"
        description={
          balance != null
            ? `You have ${balance} review credit${balance === 1 ? "" : "s"} remaining. This will use 1.`
            : "This will use one of your review credits."
        }
        confirmLabel="Request Review"
        variant="default"
        onConfirm={() => {
          onRequestReview(essay);
          setConfirming(false);
        }}
      />
    </div>
  );
}

function EnrichedEssayCard({
  essay,
  prompt,
  college,
  review,
  balance,
  onRequestReview,
  requesting,
  renderReviewAction,
}: {
  essay: Essays;
  prompt: EssayPrompt | undefined;
  college: GlobalCollege | undefined;
  review: EssayReviewStatus | undefined;
  balance: number | undefined;
  onRequestReview: (essay: Essays) => void;
  requesting: boolean;
  // overrides the default request-review control, e.g. the counselor's
  // per-student view shows "Mark review complete" instead
  renderReviewAction?: (
    essay: Essays,
    review: EssayReviewStatus | undefined,
  ) => ReactNode;
}) {
  const title = prompt?.name ?? essay.name ?? essay.type;
  const deadline = essayDeadlineLabel(prompt, college);
  const limit = prompt && `${prompt.limit_amount} ${prompt.limit_unit}`;
  const progress =
    prompt?.limit_unit === "words" &&
    essay.word_count != null &&
    prompt.limit_amount > 0
      ? Math.min(100, (essay.word_count / prompt.limit_amount) * 100)
      : undefined;
  const isCompleted = essay.status === UpdateStatusBodyStatus.completed;

  return (
    <li
      className={cn(
        "relative flex w-full flex-col gap-4 overflow-clip rounded-lg border py-6 pr-6 pl-8 sm:flex-row sm:items-start sm:justify-between",
        isCompleted
          ? "border-dashed border-muted-foreground/30 bg-muted/40"
          : "border-cream bg-white",
      )}
    >
      <div
        aria-hidden="true"
        className={cn(
          "absolute top-[-1px] bottom-[-1px] left-[-1px] w-1.5",
          needsReview(essay, review) ? "bg-destructive" : "bg-blue",
        )}
      />
      <div
        className={cn(
          "flex size-11 shrink-0 items-center justify-center rounded-lg",
          isCompleted ? "bg-muted-foreground/20" : "bg-lightest-blue",
        )}
      >
        <img src={essayFileIcon} alt="" width={17} height={20} />
      </div>

      <div className="flex min-w-0 flex-1 flex-col gap-2">
        <div className="flex flex-wrap items-center gap-2">
          <p className="max-w-[560px] truncate font-jakarta text-xl leading-[normal] font-medium text-charcoal">
            {title}
          </p>
          <StatusDropdown essay={essay} />
        </div>

        {prompt?.prompt && (
          <p className="text-sm text-dark-greyish-brown">{prompt.prompt}</p>
        )}

        {progress != null && (
          <div className="flex max-w-xs flex-col gap-1">
            <Progress value={progress} />
            <span className="text-xs text-muted-foreground">
              {essay.word_count} / {limit}
            </span>
          </div>
        )}

        <div className="flex flex-wrap items-center gap-3 text-xs text-dark-greyish-brown">
          {limit && !progress && <span>{limit}</span>}
          <span>
            Last edited {new Date(essay.updated_at).toLocaleDateString()}
          </span>
          {deadline && (
            <span className="flex items-center gap-1">
              <img src={calendarIcon} alt="" width={14} height={14} />
              Due {deadline}
            </span>
          )}
          {essay.link_to_content && (
            <a
              href={essay.link_to_content}
              target="_blank"
              rel="noreferrer"
              className="flex items-center gap-1 underline"
            >
              Open in Google Docs
              <ExternalLink className="size-3.5" aria-hidden />
            </a>
          )}
        </div>

        {isReviewCompleted(review) && review?.feedback && (
          <ReviewFeedback
            feedback={review.feedback}
            givenAt={
              review.completed_at ? new Date(review.completed_at) : undefined
            }
          />
        )}
      </div>

      <div className="flex shrink-0 flex-col items-end gap-1.5 self-start max-sm:items-start">
        {renderReviewAction ? (
          renderReviewAction(essay, review)
        ) : (
          <RequestReviewControl
            essay={essay}
            review={review}
            balance={balance}
            onRequestReview={onRequestReview}
            requesting={requesting}
          />
        )}
        {isReviewOpen(review) && <RequestedAt review={review!} />}
      </div>
    </li>
  );
}

// same grouping as EssaySections, just with the richer card below
export function EnrichedEssaySections({
  essays,
  groups,
  applicationTypes,
  prompts,
  colleges,
  reviews,
  balance,
  onRequestReview,
  requesting,
  renderReviewAction,
  // only when nothing is being filtered out does it make sense to show a
  // folder that doesn't have anything in it right now
  showEmptyFolders = true,
}: {
  essays: Essays[];
  groups: EssayGroups[];
  applicationTypes?: Record<number, string>;
  prompts: PromptMap;
  colleges: Record<number, GlobalCollege>;
  reviews: ReviewMap;
  balance: number | undefined;
  onRequestReview: (essay: Essays) => void;
  requesting: boolean;
  renderReviewAction?: (
    essay: Essays,
    review: EssayReviewStatus | undefined,
  ) => ReactNode;
  showEmptyFolders?: boolean;
}) {
  const renderCard = (essay: Essays) => (
    <EnrichedEssayCard
      key={essay.id}
      essay={essay}
      prompt={essay.prompt_id ? prompts[essay.prompt_id] : undefined}
      college={
        essay.college_id != null ? colleges[essay.college_id] : undefined
      }
      review={reviews[essay.id]}
      balance={balance}
      onRequestReview={onRequestReview}
      requesting={requesting}
      renderReviewAction={renderReviewAction}
    />
  );

  const anyNeedReview = (group: Essays[]) =>
    group.some((essay) => needsReview(essay, reviews[essay.id]));

  // a college is always its own top-level section, never nested inside a
  // folder - folders only group the essays that aren't tied to a college
  const generalEssays = essays.filter((e) => e.college_id == null);
  const byCollege = new Map<number, Essays[]>();
  for (const essay of essays) {
    if (essay.college_id == null) continue;
    byCollege.set(essay.college_id, [
      ...(byCollege.get(essay.college_id) ?? []),
      essay,
    ]);
  }

  const folderSections = groupByEssayGroup(
    generalEssays,
    groups,
    showEmptyFolders,
  );
  // skip the wrapper when it's just the one synthetic "Other essays" bucket -
  // no point in a folder around everything when there are no real folders
  const flattenFolders =
    folderSections.length === 1 && folderSections[0].id === "ungrouped";

  return (
    <div className="flex flex-col gap-6">
      {flattenFolders ? (
        <TodoAndCompleted
          essays={folderSections[0].essays}
          renderCard={renderCard}
        />
      ) : (
        folderSections.map((section) => (
          <EssaySection
            key={section.id}
            icon={<Folder className="size-5" aria-hidden />}
            openIcon={<FolderOpen className="size-5" aria-hidden />}
            title={section.name}
            count={section.essays.length}
            flagged={anyNeedReview(section.essays)}
          >
            <TodoAndCompleted essays={section.essays} renderCard={renderCard} />
          </EssaySection>
        ))
      )}
      {[...byCollege].map(([collegeId, collegeEssays]) => (
        <CollegeSection
          key={collegeId}
          collegeId={collegeId}
          applicationType={applicationTypes?.[collegeId]}
          essays={collegeEssays}
          flagged={anyNeedReview(collegeEssays)}
          renderCard={renderCard}
        />
      ))}
    </div>
  );
}
