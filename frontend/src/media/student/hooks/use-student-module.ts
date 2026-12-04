import { useEffect } from "react";

import { queryClient } from "../../../api/client";
import {
  getGetMediaAccessQueryKey,
  useGetMediaAccess,
  useRecordMediaProgress,
} from "../../../api/endpoints";
import { RecordMediaProgressInputBodyStatus } from "../../../api/models";
import { invalidateTaskQueries } from "@/task/invalidate-task-queries";

// one assigned module plus the student's progress on it.
// Opening the page marks it started; markComplete marks it done and
// markIncomplete undoes that. The backend completes or reopens the module's
// tasks to match, so cached task lists are refreshed too
export function useStudentModule(id: string) {
  // the list endpoint is the one that carries progress and due dates, and the
  // Modules page has usually cached it already. 100 is the backend's max page size
  const modulesQuery = useGetMediaAccess({ limit: 100 });
  const module = modulesQuery.data?.find((item) => item.id === id) ?? null;

  const progress = useRecordMediaProgress({
    mutation: {
      // every cached list (searched or not) now has stale progress
      onSuccess: (_access, { data }) =>
        Promise.all([
          queryClient.invalidateQueries({
            queryKey: getGetMediaAccessQueryKey(),
          }),
          data.status !== RecordMediaProgressInputBodyStatus.started &&
            invalidateTaskQueries(queryClient),
        ]),
    },
  });
  const { mutate: recordProgress } = progress;

  const notStartedId = module && !module.started_at ? module.id : null;
  useEffect(() => {
    // the backend keeps the first timestamp, so a repeat call is harmless
    if (notStartedId) {
      recordProgress({
        id: notStartedId,
        data: { status: RecordMediaProgressInputBodyStatus.started },
      });
    }
  }, [notStartedId, recordProgress]);

  const setCompleted = (completed: boolean) => {
    if (!module) return;
    progress.mutate({
      id: module.id,
      data: {
        status: completed
          ? RecordMediaProgressInputBodyStatus.completed
          : RecordMediaProgressInputBodyStatus.incomplete,
      },
    });
  };

  return {
    module,
    isLoading: modulesQuery.isLoading,
    error: modulesQuery.error,
    refetch: modulesQuery.refetch,
    markComplete: () => setCompleted(true),
    markIncomplete: () => setCompleted(false),
    // the started call on open isn't a user action, so it doesn't count
    marking:
      progress.isPending &&
      progress.variables?.data.status !==
        RecordMediaProgressInputBodyStatus.started,
    markError: progress.error,
  };
}
