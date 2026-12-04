import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { CheckCircle } from "lucide-react";

import {
  getGetEssayReviewStatusQueryKey,
  getGetEssaysFromStudentQueryKey,
  getGetEssayStatusSummaryQueryKey,
  getListCounselorPendingReviewsQueryKey,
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
  useCollegeNames,
  useColleges,
  useCollegesError,
  useReviewStatuses,
} from "../essays/essay-sections";
import { useEssayPrompts } from "../essays/use-essay-prompts";
import { invalidateTaskQueries } from "@/task/invalidate-task-queries";

// "Mark review complete" opens this to optionally leave written feedback -
// shown to the student on their Essays page once submitted
function CompleteReviewDialog({
  open,
  onOpenChange,
  pending,
  error,
  onSubmit,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  pending: boolean;
  error: unknown;
  onSubmit: (feedback: string) => void;
}) {
  const [feedback, setFeedback] = useState("");

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            onSubmit(feedback.trim());
          }}
          className="flex flex-col gap-4"
        >
          <DialogHeader>
            <DialogTitle>Complete review</DialogTitle>
          </DialogHeader>
          <Textarea
            placeholder="Feedback for the student (optional)"
            value={feedback}
            onChange={(e) => setFeedback(e.target.value)}
            rows={5}
          />
          <ErrorMessage error={error} />
          <DialogFooter>
            <Button
              type="button"
              variant="ghost"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={pending}>
              {pending ? "Submitting..." : "Mark Complete"}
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
}: {
  studentId: string;
  enabled?: boolean;
  // the cross-student overview keeps each row compact; the dedicated
  // per-student drill-in page shows the same filter chips the student sees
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
  const [targetFilter, setTargetFilter] = useState("all");

  const visibleEssays = essays.filter((e) =>
    targetFilter === "all"
      ? true
      : targetFilter === "general"
        ? e.college_id == null
        : e.college_id === Number(targetFilter),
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

  // one button, one dialog either way - if there's an open review request,
  // complete it on the ledger (feedback gets attached); otherwise this essay
  // was just flagged "Needs Review" by hand, so there's nothing on the
  // ledger to complete and this only flips the status back. No confetti
  // here - that's a student-side celebration, not a counselor action.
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
            void queryClient.invalidateQueries({
              queryKey: getGetEssayReviewStatusQueryKey(essay.id),
            });
            void queryClient.invalidateQueries({
              queryKey: getListCounselorPendingReviewsQueryKey(),
            });
            void queryClient.invalidateQueries({
              queryKey: getGetEssayStatusSummaryQueryKey(studentId),
            });
            setCompletingEssay(null);
          },
        },
      );
      return;
    }

    updateStatus.mutate(
      { essayId: essay.id, data: { status: UpdateStatusBodyStatus.completed } },
      {
        onSuccess: () => {
          void queryClient.invalidateQueries({
            queryKey: getGetEssaysFromStudentQueryKey(studentId),
          });
          void queryClient.invalidateQueries({
            queryKey: getGetEssayStatusSummaryQueryKey(studentId),
          });
          // completing the essay also completes its tasks
          void invalidateTaskQueries(queryClient);
          setCompletingEssay(null);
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
          minHeightClassName="min-h-[168px]"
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
            targetFilter === "all" || targetFilter === "general"
          }
          renderReviewAction={(essay, review: EssayReviewStatus | undefined) =>
            isReviewOpen(review) ||
            essay.status === UpdateStatusBodyStatus.in_review ? (
              <Button
                variant="secondary"
                disabled={completeReview.isPending || updateStatus.isPending}
                onClick={() => {
                  completeReview.reset();
                  updateStatus.reset();
                  setCompletingEssay(essay);
                }}
              >
                <CheckCircle className="size-4" aria-hidden />
                Mark review complete
              </Button>
            ) : null
          }
        />
      )}

      <CompleteReviewDialog
        open={completingEssay != null}
        onOpenChange={(open) => !open && setCompletingEssay(null)}
        pending={completeReview.isPending || updateStatus.isPending}
        error={completeReview.error ?? updateStatus.error}
        onSubmit={submitComplete}
      />
    </>
  );
}
