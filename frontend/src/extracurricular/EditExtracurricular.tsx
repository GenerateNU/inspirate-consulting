import { useQueryClient } from "@tanstack/react-query";
import { Link, useLocation, useNavigate, useParams } from "react-router-dom";
import {
  getGetExtracurricularQueryKey,
  getListExtracurricularsQueryKey,
  useGetExtracurricular,
  useUpdateExtracurricular,
} from "../api/endpoints";
import type { ExtracurricularDetail } from "../api/models";
import ActivityForm, { activityPageClass } from "./ActivityForm";
import type { CreateNotice } from "./CreateExtracurricular";
import { ActivityFormSkeleton } from "./ActivitySkeleton";
import {
  AchievementsSection,
  NotesSection,
  useServerAchievements,
  useServerNotes,
} from "./sections";
import {
  toActivityFormValues,
  toUpdateRequestBody,
  type ActivityFormValues,
} from "./ExtracurricularShared";
import { ErrorMessage } from "@/components/ui/error-message";

export default function EditExtracurricular() {
  const { id } = useParams();
  const numericId = Number(id);
  const { data, isLoading, error, refetch } = useGetExtracurricular(numericId, {
    query: { enabled: Number.isInteger(numericId) },
  });

  if (isLoading) {
    return (
      <ActivityFormSkeleton
        backTo={`/extracurriculars/${id}`}
        backLabel="Extracurricular"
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

  return <EditPage key={data.id} item={data} />;
}

function EditPage({ item }: { item: ExtracurricularDetail }) {
  const navigate = useNavigate();
  const location = useLocation();
  const notice = (location.state as CreateNotice | null)?.notice;
  const queryClient = useQueryClient();
  const { mutate, isPending, error } = useUpdateExtracurricular();
  const achievements = useServerAchievements(item.id, item.achievements);
  const notes = useServerNotes(item.id, item.notes);

  const handleSubmit = (values: ActivityFormValues) => {
    mutate(
      { id: item.id, data: toUpdateRequestBody(values) },
      {
        onSuccess: async () => {
          await Promise.all([
            queryClient.invalidateQueries({
              queryKey: getListExtracurricularsQueryKey(),
            }),
            queryClient.invalidateQueries({
              queryKey: getGetExtracurricularQueryKey(item.id),
            }),
          ]);
          void navigate(`/extracurriculars/${item.id}`);
        },
      },
    );
  };

  return (
    <ActivityForm
      title={item.name}
      showTitleIcon
      notice={notice}
      backTo={`/extracurriculars/${item.id}`}
      backLabel={item.name}
      initialValues={toActivityFormValues(item)}
      isPending={isPending}
      error={error}
      onSubmit={handleSubmit}
      achievements={<AchievementsSection store={achievements} />}
      notes={<NotesSection store={notes} />}
    />
  );
}
