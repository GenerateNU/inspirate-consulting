import { Link } from "react-router-dom";

import { useGetActivities, useListCounselorStudents } from "../api/endpoints";
import {
  ActivityAction,
  ActivityEssayStatus,
  CurrentUserRole,
  type Activity,
  type CounselorStudent,
} from "../api/models";
import { useAuthContext } from "../contexts/use-auth-context";
import { formatTime } from "../lib/format-relative-time";
import { Skeleton } from "@/components/ui/skeleton";
import UserAvatar from "@/components/user-avatar";
import { ErrorMessage } from "@/components/ui/error-message";

function activityCopy(activity: Activity, name: string): string {
  switch (activity.action) {
    case ActivityAction.added_school:
      return `${name} added a school`;
    case ActivityAction.removed_school:
      return `${name} removed a school`;
    case ActivityAction.added_extracurricular:
      return `${name} added an extracurricular`;
    case ActivityAction.removed_extracurricular:
      return `${name} removed an extracurricular`;
    case ActivityAction.task_past_due:
      return `${name} has a task past due`;
    case ActivityAction.essay_status_changed:
      switch (activity.essay_status) {
        case ActivityEssayStatus.in_review:
          return `${name} requested a review`;
        case ActivityEssayStatus.completed:
          return `${name} marked an essay as completed`;
        case ActivityEssayStatus.drafting:
          return `${name} moved an essay to drafting`;
        case ActivityEssayStatus.not_started:
          return `${name} moved an essay to not started`;
        case ActivityEssayStatus.archived:
          return `${name} archived an essay`;
        default:
          return `${name} updated an essay`;
      }
    default:
      return `${name} had activity`;
  }
}

function activityLink(activity: Activity): string {
  return activity.action === ActivityAction.essay_status_changed
    ? `/counselor/students/${activity.student_id}/essays`
    : `/counselor/students/${activity.student_id}`;
}

export default function RecentActivity() {
  const { role } = useAuthContext();
  const isCounselor = role === CurrentUserRole.counselor;

  const {
    data: activities,
    error: activitiesError,
    isLoading: activitiesLoading,
    refetch: refetchActivities,
  } = useGetActivities(undefined, { query: { enabled: isCounselor } });

  const {
    data: studentsData,
    error: studentsError,
    refetch: refetchStudents,
  } = useListCounselorStudents(undefined, {
    query: { enabled: isCounselor },
  });

  // Only counselors can see this panel - and the backend 403s anyone else,
  // so skip fetching and rendering entirely otherwise.
  if (!isCounselor) return null;

  const studentsById = new Map<string, CounselorStudent>(
    (studentsData ?? []).map((student) => [student.student_id, student]),
  );

  const error = activitiesError ?? studentsError;
  const items = activities ?? [];

  return (
    <section className="flex flex-col gap-4">
      <h2 className="font-jakarta text-xl leading-[normal] font-semibold text-charcoal">
        Recent Activity
      </h2>
      <div className="max-h-120 overflow-y-auto rounded-lg border border-cream bg-white px-4 py-2 shadow-card">
        {activitiesLoading &&
          Array.from({ length: 4 }, (_, i) => (
            <div key={i} className="flex items-center gap-3 py-3">
              <Skeleton className="size-9 rounded-full" />
              <div className="flex flex-1 flex-col gap-2">
                <Skeleton className="h-4 w-3/4" />
                <Skeleton className="h-3 w-1/3" />
              </div>
            </div>
          ))}
        <ErrorMessage
          variant="banner"
          error={error}
          title="Couldn't load recent activity"
          onRetry={() => {
            void refetchActivities();
            void refetchStudents();
          }}
          className="my-3"
        />
        {!activitiesLoading && !error && items.length === 0 && (
          <p className="py-3 font-host text-sm text-warm-grey-dark">
            No recent activity yet.
          </p>
        )}
        {items.map((activity) => {
          const student = studentsById.get(activity.student_id);
          const name = student?.name ?? "Unknown student";
          return (
            <div
              key={activity.id}
              className="flex items-center gap-3 border-b border-cream py-3 last:border-0"
            >
              <UserAvatar
                name={name}
                userId={student?.user_id}
                pfpKey={student?.pfp_key}
                src={student?.pfp_url}
                className="size-9"
                fallbackClassName="bg-blue font-host text-white"
              />
              <div className="min-w-0 flex-1">
                <p className="truncate font-host text-xs text-charcoal">
                  {activityCopy(activity, name)}
                </p>
                <p className="font-host text-[10px] text-warm-grey-dark">
                  {formatTime(new Date(activity.created_at))} ·{" "}
                  <Link to={activityLink(activity)} className="underline">
                    View
                  </Link>
                </p>
              </div>
            </div>
          );
        })}
      </div>
    </section>
  );
}
