import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { CheckCircle } from "lucide-react";
import { useParams } from "react-router-dom";

import {
  getGetEssayReviewStatusQueryKey,
  getGetEssayStatusSummaryQueryKey,
  getListCounselorPendingReviewsQueryKey,
  useCompleteEssayReview,
  useGetEssayGroupsFromStudent,
  useGetEssayStatusSummary,
  useGetEssaysFromStudent,
  useListCounselorStudents,
} from "../api/endpoints";
import type { Essays, EssayReviewStatus } from "../api/models";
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
import {
  EnrichedEssaySections,
  StatGrid,
  isReviewOpen,
  useColleges,
  useReviewStatuses,
} from "../essays/essay-sections";
import { ErrorMessage } from "@/components/ui/error-message";
import StudentPageHeader from "./student-page-header";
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

export default function StudentEssays() {
  const { studentId = "" } = useParams();
  const queryClient = useQueryClient();

  const essaysQuery = useGetEssaysFromStudent(studentId, undefined, {
    query: { enabled: !!studentId },
  });
  const groupsQuery = useGetEssayGroupsFromStudent(studentId, {
    query: { enabled: !!studentId },
  });
  const summaryQuery = useGetEssayStatusSummary(studentId, {
    query: { enabled: !!studentId },
  });
  const studentsQuery = useListCounselorStudents();
  const completeReview = useCompleteEssayReview();

  const essays = essaysQuery.data?.essays ?? [];
  const groups = groupsQuery.data?.essay_groups ?? [];
  const { reviews, error: reviewsError } = useReviewStatuses(essays);
  const student = studentsQuery.data?.find((s) => s.student_id === studentId);
  const collegeIds = [
    ...new Set(
      essays.flatMap((e) => (e.college_id == null ? [] : [e.college_id])),
    ),
  ];
  const colleges = useColleges(collegeIds);
  const { prompts } = useEssayPrompts(collegeIds);
  const summary = summaryQuery.data;

  const [completingEssay, setCompletingEssay] = useState<Essays | null>(null);

  const error =
    essaysQuery.error ||
    groupsQuery.error ||
    reviewsError ||
    completeReview.error;

  const submitComplete = (feedback: string) => {
    const essay = completingEssay;
    const review = essay && reviews[essay.id];
    if (!essay || !review) return;
    completeReview.mutate(
      { id: review.transaction_id, data: { feedback: feedback || undefined } },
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
  };

  return (
    // same layout as the counselor's view of a student's college list
    <div className="flex min-h-full w-full flex-col gap-5 bg-off-white py-12 pr-20 pl-[58px] max-lg:px-6">
      <StudentPageHeader
        title={student ? `${student.name}’s Essays` : "Essays"}
        backTo={`/counselor/students/${studentId}`}
      />
      <div className="flex w-full flex-col gap-6 pl-[57px] max-lg:pl-0">
        <StatGrid
          stats={[
            { label: "Not Started", value: summary?.not_started ?? 0 },
            { label: "In Drafting", value: summary?.drafting ?? 0 },
            {
              label: "Needs Review",
              value: summary?.in_review ?? 0,
              highlight: true,
            },
            { label: "Completed", value: summary?.completed ?? 0 },
          ]}
        />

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
              isReviewOpen(review) ? (
                <Button
                  variant="secondary"
                  disabled={completeReview.isPending}
                  onClick={() => setCompletingEssay(essay)}
                >
                  <CheckCircle className="size-4" aria-hidden />
                  Mark review complete
                </Button>
              ) : null
            }
          />
        )}
      </div>

      <CompleteReviewDialog
        open={completingEssay != null}
        onOpenChange={(open) => !open && setCompletingEssay(null)}
        pending={completeReview.isPending}
        error={completeReview.error}
        onSubmit={submitComplete}
      />
    </div>
  );
}
