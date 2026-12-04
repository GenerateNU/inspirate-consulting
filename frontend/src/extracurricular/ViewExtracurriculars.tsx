import { useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "react-router-dom";
import {
  getGetExtracurricularQueryKey,
  getListExtracurricularsQueryKey,
  useGetExtracurricular,
  useUpdateExtracurricular,
} from "../api/endpoints";
import type { ExtracurricularDetail } from "../api/models";
import { activityPageClass } from "./ActivityForm";
import ActivityView from "./ActivityView";
import { ActivityViewSkeleton } from "./ActivitySkeleton";
import { ErrorMessage } from "@/components/ui/error-message";

export default function ViewExtracurricular() {
  const { id } = useParams();
  const numericId = Number(id);
  const { data, isLoading, error, refetch } = useGetExtracurricular(numericId, {
    query: { enabled: Number.isInteger(numericId) },
  });
  const queryClient = useQueryClient();
  const updateReady = useUpdateExtracurricular({
    mutation: {
      onSuccess: (updated) => {
        queryClient.setQueryData<ExtracurricularDetail>(
          getGetExtracurricularQueryKey(updated.id),
          (current) =>
            current && {
              ...current,
              ready_for_application: updated.ready_for_application,
            },
        );
        void queryClient.invalidateQueries({
          queryKey: getListExtracurricularsQueryKey(),
        });
      },
    },
  });

  if (isLoading) {
    return (
      <ActivityViewSkeleton
        backTo="/extracurriculars"
        backLabel="Extracurriculars"
      />
    );
  }
  if (error || !data) {
    const loadFailed = !!error && error.status !== 404;
    return (
      <div className={activityPageClass}>
        <ErrorMessage
          variant="banner"
          title={loadFailed ? "Couldn't load this extracurricular" : undefined}
          error={error}
          message={
            loadFailed
              ? undefined
              : "This extracurricular doesn't exist or was removed."
          }
          onRetry={loadFailed ? refetch : undefined}
          action={
            <Link to="/extracurriculars" className="underline">
              Back to extracurriculars
            </Link>
          }
        />
      </div>
    );
  }

  return (
    <ActivityView
      item={data}
      backTo="/extracurriculars"
      backLabel="Extracurriculars"
      editTo={`/extracurriculars/${data.id}/edit`}
      onReadyChange={(ready_for_application) =>
        updateReady.mutate({ id: data.id, data: { ready_for_application } })
      }
      readyPending={updateReady.isPending}
      readyError={updateReady.error}
    />
  );
}
