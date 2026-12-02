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
import {
  EnrichedEssaySections,
  isReviewOpen,
  useColleges,
  useReviewStatuses,
} from "../essays/essay-sections";
import { useEssayPrompts } from "../essays/use-essay-prompts";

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
}: {
  studentId: string;
  enabled?: boolean;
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
  const { prompts } = useEssayPrompts(collegeIds);

  const [completingEssay, setCompletingEssay] = useState<Essays | null>(null);

  const error =
    essaysQuery.error ||
    groupsQuery.error ||
    reviewsError ||
    completeReview.error ||
    updateStatus.error;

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
          setCompletingEssay(null);
        },
      },
    );
  };

  if (!active) return null;

  return (
    <>
      <ErrorMessage variant="banner" error={error} />

      {essaysQuery.isLoading || groupsQuery.isLoading ? (
        <p>Loading...</p>
      ) : essays.length === 0 ? (
        <Card className="p-8 text-center text-muted-foreground">
          This student has no essays yet.
        </Card>
      ) : (
        <EnrichedEssaySections
          essays={essays}
          groups={groups}
          prompts={prompts}
          colleges={colleges}
          reviews={reviews}
          balance={undefined}
          onRequestReview={() => {}}
          requesting={false}
          renderReviewAction={(
            essay,
            review: EssayReviewStatus | undefined,
          ) =>
            isReviewOpen(review) ||
            essay.status === UpdateStatusBodyStatus.in_review ? (
              <Button
                variant="secondary"
                disabled={completeReview.isPending || updateStatus.isPending}
                onClick={() => setCompletingEssay(essay)}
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
        pending={completeReview.isPending}
        error={completeReview.error}
        onSubmit={submitComplete}
      />
    </>
  );
}
