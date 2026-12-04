import { useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "react-router-dom";
import {
  getGetExtracurricularQueryKey,
  getListExtracurricularsQueryKey,
  useGetExtracurricular,
  useUpdateExtracurricular,
} from "../api/endpoints";
import type { Extracurricular, ExtracurricularDetail } from "../api/models";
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
  // the toggle and the description save separately, so each has its own
  // pending and error state; both put the saved fields straight into the page
  const savedOptions = {
    mutation: {
      onSuccess: (updated: Extracurricular) => {
        queryClient.setQueryData<ExtracurricularDetail>(
          getGetExtracurricularQueryKey(updated.id),
          (current) => current && { ...current, ...updated },
        );
        void queryClient.invalidateQueries({
          queryKey: getListExtracurricularsQueryKey(),
        });
      },
    },
  };
  const updateReady = useUpdateExtracurricular(savedOptions);
  const updateDescription = useUpdateExtracurricular(savedOptions);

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
      onSaveDescription={(description) =>
        updateDescription.mutate({
          id: data.id,
          // empty clears it, like the edit form
          data: { application_description: description.trim() || null },
        })
      }
      descriptionSaving={updateDescription.isPending}
      descriptionError={updateDescription.error}
    />
  );
}
