import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { useQueryClient } from "@tanstack/react-query";
import {
  getGetStudentQueryKey,
  useGetStudent,
  useFetchUser,
  useGrantStudentReviewBalance,
} from "../api/endpoints";
import {
  GetTodoItemsSortBy,
  GetTodoItemsSortOrder,
  GetTodoItemsStatus,
} from "../api/models";
import { graduationYearLabel } from "../lib/graduation-year";
import { formatDeadline } from "../task/todoShared";
import { useTodoPages } from "../task/useTodoList";
import { ErrorMessage } from "@/components/ui/error-message";
import { Skeleton } from "@/components/ui/skeleton";
import {
  InlineSkeleton,
  RowListSkeleton,
  skeletonTint,
} from "@/components/loading-skeletons";
import StudentPageHeader from "./student-page-header";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { reviewResetLabel } from "@/lib/review-reset";

//validate URL before anything is fetched
export default function CounselorStudentTasks() {
  const { id } = useParams();

  if (!id) {
    return (
      <div className="p-10">
        <ErrorMessage
          variant="banner"
          message="No student was specified."
          action={
            <Link to="/counselor-students" className="underline">
              Back to students
            </Link>
          }
        />
      </div>
    );
  }
  return <CounselorStudentTasksContent studentId={id} />;
}

function AddReviewCreditsForm({ studentId }: { studentId: string }) {
  const queryClient = useQueryClient();
  const [amount, setAmount] = useState("");
  const grantCredits = useGrantStudentReviewBalance();

  const handleSubmit = (event: React.SubmitEvent<HTMLFormElement>) => {
    event.preventDefault();
    grantCredits.mutate(
      { id: studentId, data: { amount: Number(amount) } },
      {
        onSuccess: () => {
          setAmount("");
          void queryClient.invalidateQueries({
            queryKey: getGetStudentQueryKey(studentId),
          });
        },
      },
    );
  };

  return (
    <form onSubmit={handleSubmit} className="mt-2 flex w-full flex-col gap-2">
      <div className="flex gap-2">
        <Input
          aria-label="Review credits to add"
          placeholder="Credits"
          type="number"
          min="1"
          step="1"
          value={amount}
          onChange={(e) => setAmount(e.target.value)}
          required
          className="h-8 text-xs md:text-xs"
        />
        <Button type="submit" size="sm" disabled={grantCredits.isPending}>
          Add credits
        </Button>
      </div>
      {grantCredits.error && (
        <ErrorMessage error={grantCredits.error} size="xs" />
      )}
    </form>
  );
}

//only rendered with studentID
function CounselorStudentTasksContent({ studentId }: { studentId: string }) {
  const studentQuery = useGetStudent(studentId, {
    query: { enabled: studentId !== "" },
  });
  const student = studentQuery.data;

  const userId = student?.user_id ?? "";
  const userQuery = useFetchUser(userId, { query: { enabled: userId !== "" } });
  const user = userQuery.data;

  if (studentQuery.isLoading || userQuery.isLoading) {
    return <CounselorStudentTasksSkeleton studentId={studentId} />;
  }
  if (studentQuery.error || !student)
    return (
      <div className="p-10">
        <ErrorMessage
          variant="banner"
          title="Couldn't load this student"
          error={studentQuery.error}
          message={studentQuery.error ? undefined : "Student not found."}
          onRetry={studentQuery.error ? studentQuery.refetch : undefined}
        />
      </div>
    );

  const name = user?.name ?? "Student";
  const resetLabel = reviewResetLabel(student.next_review_replenish_at);

  return (
    // same layout as the counselor's view of a student's college list
    <div className="flex min-h-full w-full flex-col gap-5 bg-off-white py-12 pr-20 pl-[58px] max-lg:px-6">
      <StudentPageHeader
        title={`${name}’s Tasks`}
        backTo={`/counselor/students/${studentId}`}
      />

      <div className="flex gap-8 pl-[57px] max-lg:pl-0">
        {/* Left: profile card */}
        <div className="flex w-56 flex-col items-center gap-2 bg-white p-4">
          {/* PLACEHOLDER: profile photo */}
          <div className="h-20 w-20 rounded-full bg-gray-300" />
          <p className="font-semibold">{name}</p>

          <p className="mt-2 text-sm font-semibold">Student Info</p>
          <ul className="text-xs">
            <li>
              Graduation Year: {graduationYearLabel(student.graduation_year)}
            </li>
            <li>High School: {student.organization ?? "Not set"}</li>
            <li>Major of Interest: {student.student_interest ?? "Not set"}</li>
            <li>
              Review Balance: {student.review_balance}
              {resetLabel && ` (resets ${resetLabel})`}
            </li>
          </ul>
          <AddReviewCreditsForm studentId={studentId} />

          {/* PLACEHOLDER: progress status needs this student's tasks */}
          <p className="mt-2 text-sm font-semibold">Progress Status</p>
          <p className="text-xs text-gray-500">Not available yet</p>
        </div>

        {/* Right: legend, assign button, task list */}
        <div className="flex flex-1 flex-col gap-4">
          <div className="flex items-center justify-between">
            <div className="flex gap-12 text-xs">
              <span>Extracurriculars</span>
              <span>Essays</span>
              <span>Modules</span>
            </div>

            <Link
              to={`/assign-task?studentId=${studentId}`}
              className="rounded bg-black px-6 py-2 text-white"
            >
              Assign Task →
            </Link>
          </div>

          <StudentTaskRows studentId={studentId} />
        </div>
      </div>
    </div>
  );
}

// This student's tasks, newest first, each with a link to edit it
function StudentTaskRows({ studentId }: { studentId: string }) {
  const { items, error, isLoading, hasMore, isLoadingMore, loadMore, refresh } =
    useTodoPages(
      {
        student_id: studentId,
        status: GetTodoItemsStatus.all,
        sort_by: GetTodoItemsSortBy.created_at,
        sort_order: GetTodoItemsSortOrder.desc,
      },
      "",
    );

  if (isLoading) return <TaskRowsSkeleton />;
  if (error)
    return (
      <ErrorMessage
        variant="banner"
        title="Couldn't load tasks"
        error={error}
        onRetry={refresh}
      />
    );
  if (items.length === 0)
    return (
      <p className="font-host text-sm text-dark-greyish-brown">
        No tasks assigned yet. Choose Assign Task to give this student one.
      </p>
    );

  return (
    <div className="flex flex-col gap-2">
      <ul className="flex flex-col gap-2">
        {items.map((task) => (
          <li
            key={task.id}
            className="flex items-center justify-between gap-4 rounded-lg bg-white px-4 py-3"
          >
            <div className="min-w-0">
              <p
                className={`truncate text-sm font-medium ${task.completed_at ? "text-gray-500 line-through" : ""}`}
              >
                {task.title}
              </p>
              {task.deadline && (
                <p className="text-xs text-gray-500">
                  Due {formatDeadline(task.deadline)}
                </p>
              )}
            </div>
            <Link
              to={`/counselor/students/${studentId}/tasks/${task.id}/edit`}
              className="shrink-0 text-sm underline"
            >
              Edit
            </Link>
          </li>
        ))}
      </ul>
      {hasMore && (
        <button
          type="button"
          onClick={() => void loadMore()}
          disabled={isLoadingMore}
          className="self-start px-4 py-1 text-sm"
        >
          {isLoadingMore ? "Loading..." : "Load more"}
        </button>
      )}
    </div>
  );
}

function TaskRowsSkeleton() {
  return (
    <RowListSkeleton
      label="Loading tasks"
      count={4}
      rowClassName="h-[60px] rounded-lg"
    />
  );
}

// page frame with the header, profile card and task rows as placeholders
function CounselorStudentTasksSkeleton({ studentId }: { studentId: string }) {
  return (
    <div className="flex min-h-full w-full flex-col gap-5 bg-off-white py-12 pr-20 pl-[58px] max-lg:px-6">
      <StudentPageHeader
        title={<InlineSkeleton className="h-8 w-56" />}
        backTo={`/counselor/students/${studentId}`}
      />
      <div
        role="status"
        aria-label="Loading student"
        className="flex gap-8 pl-[57px] max-lg:pl-0"
      >
        <div className="flex w-56 flex-col items-center gap-3 bg-white p-4">
          <Skeleton className={`size-20 rounded-full ${skeletonTint}`} />
          <Skeleton className={`h-4 w-28 ${skeletonTint}`} />
          {[0, 1, 2, 3].map((i) => (
            <Skeleton key={i} className={`h-3 w-full ${skeletonTint}`} />
          ))}
        </div>
        <div className="flex flex-1 flex-col gap-4">
          <Skeleton className={`h-9 w-36 self-end rounded ${skeletonTint}`} />
          <TaskRowsSkeleton />
        </div>
      </div>
    </div>
  );
}
