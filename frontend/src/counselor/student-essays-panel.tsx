import { useEffect, useRef, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, ArrowRight, Check, ExternalLink } from "lucide-react";
import { cn } from "cn";

import {
  getGetEssayReviewStatusQueryKey,
  getGetEssaysFromStudentQueryKey,
  getGetEssayStatusSummaryQueryKey,
  getListCounselorEssaysQueryKey,
  getListCounselorPendingReviewsQueryKey,
  getListCounselorStudentsQueryKey,
  useCompleteEssayReview,
  useGetEssayGroupsFromStudent,
  useGetEssaysFromStudent,
  useUpdateEssayStatus,
} from "../api/endpoints";
import {
  UpdateStatusBodyStatus,
  type Essays,
  type EssayReviewStatus,
} from "../api/models";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Textarea } from "@/components/ui/textarea";
import { ErrorMessage } from "@/components/ui/error-message";
import { AccentCardListSkeleton } from "@/components/loading-skeletons";
import ChoiceChips from "../college/utils/components/choice-chips";
import {
  EnrichedEssaySections,
  isReviewOpen,
  needsReview,
  ReviewFeedback,
  useCollegeNames,
  useColleges,
  useCollegesError,
  useReviewStatuses,
} from "../essays/essay-sections";
import { useEssayPrompts } from "../essays/use-essay-prompts";

type ReviewStep = "write" | "preview";

const reviewSteps: { id: ReviewStep; label: string }[] = [
  { id: "write", label: "Write feedback" },
  { id: "preview", label: "Preview" },
];

function ReviewSteps({ current }: { current: ReviewStep }) {
  return (
    <ol className="flex items-center gap-2 text-xs">
      {reviewSteps.map((step, i) => {
        const active = step.id === current;
        return (
          <li key={step.id} className="flex items-center gap-2">
            {i > 0 && <span aria-hidden className="h-px w-6 bg-cream" />}
            <span
              aria-current={active ? "step" : undefined}
              className={cn(
                "flex items-center gap-1.5",
                active ? "font-medium text-charcoal" : "text-muted-foreground",
              )}
            >
              <span
                className={cn(
                  "flex size-5 items-center justify-center rounded-full text-[11px] transition-colors",
                  active
                    ? "bg-dark-green text-white"
                    : "bg-muted text-muted-foreground",
                )}
              >
                {i + 1}
              </span>
              {step.label}
            </span>
          </li>
        );
      })}
    </ol>
  );
}

function CompleteReviewDialog({
  open,
  onOpenChange,
  essayTitle,
  essayLink,
  canLeaveFeedback,
  pending,
  error,
  onSubmit,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  essayTitle: string;
  essayLink: string | undefined;
  canLeaveFeedback: boolean;
  pending: boolean;
  error: unknown;
  onSubmit: (feedback: string) => void;
}) {
  const [feedback, setFeedback] = useState("");
  const [step, setStep] = useState<ReviewStep>("write");
  // the textarea that had focus is gone in the preview, so hand focus to the
  // button that finishes the review rather than letting it fall to the dialog
  const submitRef = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (step === "preview") submitRef.current?.focus();
  }, [step]);
  const trimmed = feedback.trim();
  const writing = canLeaveFeedback && step === "write";
  const previewing = canLeaveFeedback && step === "preview";

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (writing) setStep("preview");
            else onSubmit(trimmed);
          }}
          className="flex flex-col gap-5"
        >
          <DialogHeader>
            <DialogTitle>Complete review</DialogTitle>
            <DialogDescription className="flex flex-wrap items-center gap-x-3 gap-y-1">
              <span className="font-medium text-charcoal">{essayTitle}</span>
              {essayLink && (
                <a
                  href={essayLink}
                  target="_blank"
                  rel="noreferrer"
                  className="flex items-center gap-1 text-xs underline"
                >
                  Open in Google Docs
                  <ExternalLink className="size-3" aria-hidden />
                </a>
              )}
            </DialogDescription>
          </DialogHeader>

          {canLeaveFeedback && <ReviewSteps current={step} />}

          {writing && (
            <label className="flex flex-col gap-2">
              <span className="text-sm font-medium text-charcoal">
                Feedback{" "}
                <span className="font-normal text-muted-foreground">
                  (optional)
                </span>
              </span>
              <Textarea
                autoFocus
                placeholder="Notes for the student"
                value={feedback}
                onChange={(e) => setFeedback(e.target.value)}
                className="min-h-32"
              />
            </label>
          )}

          {previewing &&
            (trimmed ? (
              <ReviewFeedback feedback={trimmed} givenAt={new Date()} />
            ) : (
              <p className="rounded-md border border-dashed border-cream p-3 text-sm text-muted-foreground">
                No feedback. The review will be completed without a note.
              </p>
            ))}

          <ErrorMessage error={error} />
          <DialogFooter>
            {previewing ? (
              <Button
                type="button"
                variant="ghost"
                disabled={pending}
                onClick={() => setStep("write")}
              >
                <ArrowLeft aria-hidden />
                Edit
              </Button>
            ) : (
              <Button
                type="button"
                variant="ghost"
                onClick={() => onOpenChange(false)}
              >
                Cancel
              </Button>
            )}
            <Button
              ref={submitRef}
              type="submit"
              disabled={pending}
              className="bg-dark-green text-white hover:bg-forest"
            >
              {writing ? (
                <>
                  Preview
                  <ArrowRight aria-hidden />
                </>
              ) : pending ? (
                "Completing..."
              ) : (
                "Complete review"
              )}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}

// The same enriched essay cards a student sees on their own Essays page,
// embedded in a counselor page - the per-student drill-in and the
// cross-student overview both use this.
export default function StudentEssaysPanel({
  studentId,
  enabled = true,
  showFilter = false,
  needsReviewOnly = false,
}: {
  studentId: string;
  enabled?: boolean;
  needsReviewOnly?: boolean;
  showFilter?: boolean;
}) {
  const queryClient = useQueryClient();
  const active = enabled && !!studentId;

  const essaysQuery = useGetEssaysFromStudent(studentId, undefined, {
    query: { enabled: active },
  });
  const groupsQuery = useGetEssayGroupsFromStudent(studentId, {
    query: { enabled: active },
  });
  const completeReview = useCompleteEssayReview();
  const updateStatus = useUpdateEssayStatus();

  const essays = essaysQuery.data?.essays ?? [];
  const groups = groupsQuery.data?.essay_groups ?? [];
  const { reviews, error: reviewsError } = useReviewStatuses(essays);
  const collegeIds = [
    ...new Set(
      essays.flatMap((e) => (e.college_id == null ? [] : [e.college_id])),
    ),
  ];
  const colleges = useColleges(collegeIds);
  const collegesError = useCollegesError(collegeIds);
  const collegeNames = useCollegeNames(collegeIds);
  const promptsQuery = useEssayPrompts(collegeIds);
  const { prompts } = promptsQuery;

  const [completingEssay, setCompletingEssay] = useState<Essays | null>(null);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [targetFilter, setTargetFilter] = useState("all");

  const visibleEssays = essays.filter(
    (e) =>
      (targetFilter === "all"
        ? true
        : targetFilter === "general"
          ? e.college_id == null
          : e.college_id === Number(targetFilter)) &&
      (!needsReviewOnly || needsReview(e, reviews[e.id])),
  );
  const filterOptions = [
    { value: "all", label: "All" },
    { value: "general", label: "Common App" },
    ...collegeIds.map((id) => ({ value: String(id), label: collegeNames[id] })),
  ];

  // anything the panel couldn't load
  const loadError =
    essaysQuery.error ||
    groupsQuery.error ||
    reviewsError ||
    collegesError ||
    promptsQuery.error;
  // refetch whatever failed (including the per-essay and per-college lookups)
  const retryLoad = () =>
    queryClient.refetchQueries({
      predicate: (query) => query.state.status === "error",
    });

  const refreshAfterReview = (essayId: string) => {
    for (const queryKey of [
      getGetEssayReviewStatusQueryKey(essayId),
      getGetEssaysFromStudentQueryKey(studentId),
      getGetEssayStatusSummaryQueryKey(studentId),
      getListCounselorEssaysQueryKey(),
      getListCounselorPendingReviewsQueryKey(),
      getListCounselorStudentsQueryKey(),
    ]) {
      void queryClient.invalidateQueries({ queryKey });
    }
  };

  const submitComplete = (feedback: string) => {
    const essay = completingEssay;
    if (!essay) return;
    const review = reviews[essay.id];

    if (review && isReviewOpen(review)) {
      completeReview.mutate(
        {
          id: review.transaction_id,
          data: { feedback: feedback || undefined },
        },
        {
          onSuccess: () => {
            refreshAfterReview(essay.id);
            setDialogOpen(false);
          },
        },
      );
      return;
    }

    updateStatus.mutate(
      { essayId: essay.id, data: { status: UpdateStatusBodyStatus.drafting } },
      {
        onSuccess: () => {
          refreshAfterReview(essay.id);
          setDialogOpen(false);
        },
      },
    );
  };

  if (!active) return null;

  return (
    <>
      <ErrorMessage
        variant="banner"
        title="Some of this student's essay info couldn't load"
        error={loadError}
        onRetry={retryLoad}
      />

      {showFilter && essays.length > 0 && (
        <ChoiceChips
          label="Filter by school"
          options={filterOptions}
          value={targetFilter}
          onChange={(value) => setTargetFilter(value ?? "all")}
        />
      )}

      {essaysQuery.isLoading || groupsQuery.isLoading ? (
        <AccentCardListSkeleton
          label="Loading essays"
          accentClassName="bg-blue"
          minHeightClassName="min-h-[120px]"
          count={2}
        />
      ) : essays.length === 0 ? (
        <Card className="p-8 text-center text-muted-foreground">
          This student has no essays yet.
        </Card>
      ) : visibleEssays.length === 0 ? (
        <Card className="p-8 text-center text-muted-foreground">
          No essays match this filter.
        </Card>
      ) : (
        <EnrichedEssaySections
          essays={visibleEssays}
          groups={groups}
          prompts={prompts}
          colleges={colleges}
          reviews={reviews}
          balance={undefined}
          onRequestReview={() => {}}
          requesting={false}
          showEmptyFolders={
            !needsReviewOnly &&
            (targetFilter === "all" || targetFilter === "general")
          }
          renderReviewAction={(essay, review: EssayReviewStatus | undefined) =>
            needsReview(essay, review) ? (
              <Button
                size="sm"
                disabled={completeReview.isPending || updateStatus.isPending}
                onClick={() => {
                  completeReview.reset();
                  updateStatus.reset();
                  setCompletingEssay(essay);
                  setDialogOpen(true);
                }}
                className="bg-dark-green text-white hover:bg-forest"
              >
                <Check aria-hidden />
                Review Essay
              </Button>
            ) : null
          }
        />
      )}

      <CompleteReviewDialog
        key={completingEssay?.id}
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        essayTitle={
          completingEssay
            ? ((completingEssay.prompt_id
                ? prompts[completingEssay.prompt_id]?.name
                : undefined) ??
              completingEssay.name ??
              completingEssay.type)
            : ""
        }
        essayLink={completingEssay?.link_to_content ?? undefined}
        canLeaveFeedback={
          completingEssay != null && isReviewOpen(reviews[completingEssay.id])
        }
        pending={completeReview.isPending || updateStatus.isPending}
        error={completeReview.error ?? updateStatus.error}
        onSubmit={submitComplete}
      />
    </>
  );
}
