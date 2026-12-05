import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { useQueryClient } from "@tanstack/react-query";
import { ListTodo, Plus } from "lucide-react";
import {
  getGetStudentQueryKey,
  getGetTodoItemsQueryKey,
  useDeleteTodoItem,
  useGetStudent,
  useFetchUser,
  useGrantStudentReviewBalance,
  useUpdateTodoItemCompleted,
} from "../api/endpoints";
import {
  GetTodoItemsSortBy,
  GetTodoItemsSortOrder,
  GetTodoItemsStatus,
  type TodoItem,
} from "../api/models";
import { graduationYearLabel } from "../lib/graduation-year";
import { useTodoPages } from "../task/useTodoList";
import { ErrorMessage } from "@/components/ui/error-message";
import { Skeleton } from "@/components/ui/skeleton";
import { InlineSkeleton, skeletonTint } from "@/components/loading-skeletons";
import StudentPageHeader from "./student-page-header";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Input } from "@/components/ui/input";
import UserAvatar from "@/components/user-avatar";
import { cn } from "@/lib/utils";
import { reviewResetLabel } from "@/lib/review-reset";
import ProfileTaskRow from "./student-profile/profile-task-row";
import {
  outlineButtonClassName,
  panelClassName,
  primaryButtonClassName,
  sectionTitleClassName,
} from "./student-profile/profile-styles";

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
    <form onSubmit={handleSubmit} className="flex w-full flex-col gap-2">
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
          className="h-8 min-w-0 border-greyish-brown bg-white font-host text-xs text-charcoal shadow-none md:text-xs"
        />
        <Button
          type="submit"
          disabled={grantCredits.isPending}
          className={cn(primaryButtonClassName, "h-8 shrink-0")}
        >
          Add credits
        </Button>
      </div>
      {grantCredits.error && (
        <ErrorMessage error={grantCredits.error} size="xs" />
      )}
    </form>
  );
}

interface DetailProps {
  label: string;
  value: string;
  muted?: boolean;
}

// a label over its value, as on the student profile's details card
function Detail({ label, value, muted = false }: DetailProps) {
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <dt className="font-host text-[10px] text-dark-greyish-brown">{label}</dt>
      <dd
        className={cn(
          "font-host text-xs break-words",
          muted ? "text-warm-grey" : "text-charcoal",
        )}
      >
        {value}
      </dd>
    </div>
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

      <div className="flex items-start gap-5 pl-[57px] max-lg:flex-col max-lg:pl-0">
        {/* Left: profile card */}
        <Card
          className={cn(panelClassName, "w-60 shrink-0 gap-5 max-lg:w-full")}
        >
          <div className="flex flex-col items-center gap-3 text-center">
            <UserAvatar
              name={name}
              userId={user?.id}
              pfpKey={user?.pfp_key}
              className="size-20 ring-4 ring-cream"
              fallbackClassName="bg-warm-grey-dark font-host text-2xl font-normal text-white"
            />
            <p className="font-jakarta text-base leading-[normal] font-bold break-words text-charcoal">
              {name}
            </p>
          </div>

          <hr className="border-cream" />

          <section className="flex flex-col gap-3">
            <h2 className="font-host text-sm text-charcoal">Student info</h2>
            <dl className="flex flex-col gap-3">
              <Detail
                label="Graduation year"
                value={graduationYearLabel(student.graduation_year)}
                muted={student.graduation_year == null}
              />
              <Detail
                label="High school"
                value={student.organization || "Not set"}
                muted={!student.organization}
              />
              <Detail
                label="Major of interest"
                value={student.student_interest || "Not set"}
                muted={!student.student_interest}
              />
              <Detail
                label="Review balance"
                value={`${student.review_balance}${resetLabel ? ` (resets ${resetLabel})` : ""}`}
              />
            </dl>
            <AddReviewCreditsForm studentId={studentId} />
          </section>

          <hr className="border-cream" />

          {/* PLACEHOLDER: progress status needs this student's tasks */}
          <section className="flex flex-col gap-1">
            <h2 className="font-host text-sm text-charcoal">Progress status</h2>
            <p className="font-host text-xs text-warm-grey">
              Not available yet
            </p>
          </section>
        </Card>

        {/* Right: every task, with links to the student's other pages */}
        <Card
          className={cn(panelClassName, "min-w-0 flex-1 gap-4 self-stretch")}
        >
          <div className="flex flex-wrap items-center gap-3">
            <ListTodo className="size-5 text-charcoal" strokeWidth={1.75} />
            <h2 className={sectionTitleClassName}>All tasks</h2>
            <div className="ml-auto flex flex-wrap gap-2">
              <Button
                asChild
                variant="outline"
                className={outlineButtonClassName}
              >
                <Link to={`/counselor/students/${studentId}/extracurriculars`}>
                  Extracurriculars
                </Link>
              </Button>
              <Button
                asChild
                variant="outline"
                className={outlineButtonClassName}
              >
                <Link to={`/counselor/students/${studentId}/essays`}>
                  Essays
                </Link>
              </Button>
              <Button asChild className={primaryButtonClassName}>
                <Link to={`/assign-task?studentId=${studentId}`}>
                  <Plus className="size-3.5" strokeWidth={2} />
                  Assign task
                </Link>
              </Button>
            </div>
          </div>

          <StudentTaskRows studentId={studentId} />
        </Card>
      </div>
    </div>
  );
}

// This student's tasks, newest first, in the same rows as This Week's Tasks
function StudentTaskRows({ studentId }: { studentId: string }) {
  const queryClient = useQueryClient();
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
  const [pendingDelete, setPendingDelete] = useState<TodoItem | null>(null);

  const refreshTasks = () =>
    queryClient.invalidateQueries({ queryKey: getGetTodoItemsQueryKey() });
  const toggleCompleted = useUpdateTodoItemCompleted({
    mutation: { onSuccess: refreshTasks },
  });
  const deleteTask = useDeleteTodoItem({
    mutation: { onSuccess: refreshTasks },
  });

  const confirmDelete = () => {
    if (!pendingDelete) return;
    deleteTask.mutate(
      { id: pendingDelete.id },
      { onSuccess: () => setPendingDelete(null) },
    );
  };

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
        No tasks assigned yet. Choose Assign task to give this student one.
      </p>
    );

  return (
    <div className="flex flex-col gap-3">
      <ErrorMessage
        error={toggleCompleted.error}
        prefix="Couldn't update the task"
      />
      <ul className="flex flex-col gap-2">
        {items.map((task) => (
          <ProfileTaskRow
            key={task.id}
            task={task}
            studentId={studentId}
            onToggleComplete={(task) =>
              toggleCompleted.mutate({
                id: task.id,
                data: { completed: task.completed_at == null },
              })
            }
            onDelete={(task) => {
              deleteTask.reset();
              setPendingDelete(task);
            }}
          />
        ))}
      </ul>
      {hasMore && (
        <Button
          type="button"
          variant="outline"
          onClick={() => void loadMore()}
          disabled={isLoadingMore}
          className={cn(outlineButtonClassName, "self-start")}
        >
          {isLoadingMore ? "Loading..." : "Load more"}
        </Button>
      )}

      <ConfirmDialog
        open={pendingDelete != null}
        onOpenChange={(open) => !open && setPendingDelete(null)}
        title="Are you sure you want to delete this task?"
        description="Once deleted, this cannot be recovered."
        error={deleteTask.error}
        errorPrefix="Couldn't delete the task"
        confirmLabel="Delete"
        pendingLabel="Deleting..."
        pending={deleteTask.isPending}
        onConfirm={confirmDelete}
      />
    </div>
  );
}

function TaskRowsSkeleton() {
  return (
    <div
      role="status"
      aria-label="Loading tasks"
      className="flex flex-col gap-2"
    >
      {[0, 1, 2, 3].map((i) => (
        <Skeleton
          key={i}
          className={`h-[62px] w-full rounded-md ${skeletonTint}`}
        />
      ))}
    </div>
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
        className="flex items-start gap-5 pl-[57px] max-lg:flex-col max-lg:pl-0"
      >
        <Card
          className={cn(panelClassName, "w-60 shrink-0 gap-5 max-lg:w-full")}
        >
          <div className="flex flex-col items-center gap-3">
            <Skeleton className={`size-20 rounded-full ${skeletonTint}`} />
            <Skeleton className={`h-4 w-28 ${skeletonTint}`} />
          </div>
          <div className="flex flex-col gap-3">
            {[0, 1, 2, 3].map((i) => (
              <Skeleton key={i} className={`h-7 w-full ${skeletonTint}`} />
            ))}
          </div>
        </Card>
        <Card
          className={cn(panelClassName, "min-w-0 flex-1 gap-4 self-stretch")}
        >
          <Skeleton className={`h-7 w-full rounded ${skeletonTint}`} />
          <TaskRowsSkeleton />
        </Card>
      </div>
    </div>
  );
}
