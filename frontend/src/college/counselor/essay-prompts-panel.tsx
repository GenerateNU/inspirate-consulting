import { ErrorMessage } from "@/components/ui/error-message";
import { RowListSkeleton } from "@/components/loading-skeletons";
import { useState } from "react";
import { Pencil, Plus } from "lucide-react";

import {
  getListEssayPromptsQueryKey,
  useDeleteEssayPrompt,
  useListEssayPrompts,
} from "../../api/endpoints";
import type { EssayPrompt } from "../../api/models";
import { useQueryClient } from "@tanstack/react-query";
import trashIcon from "@/assets/college/trash.svg";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import Tag from "../utils/components/tag";
import PromptEditorModal from "./prompt-editor-modal";

// avoids a circular import with college-details.tsx, which imports this panel
const addPromptButtonClassName =
  "rounded-lg bg-dark-green px-4 py-2 font-host text-xs leading-[normal] text-white hover:bg-dark-green/90 disabled:cursor-not-allowed disabled:opacity-50";

function PromptRow({
  prompt,
  editable,
  onEdit,
  onDelete,
}: {
  prompt: EssayPrompt;
  editable: boolean;
  onEdit: () => void;
  onDelete: () => void;
}) {
  return (
    <li className="flex items-start justify-between gap-4 rounded-lg border border-cream bg-white p-4">
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-jakarta text-base font-medium text-charcoal">
            {prompt.name}
          </span>
          <Tag tone="grey">
            {prompt.limit_amount}{" "}
            {prompt.limit_unit === "words" ? "Word" : "Character"} Limit
          </Tag>
        </div>
        <p className="font-host text-sm text-dark-greyish-brown">
          {prompt.prompt}
        </p>
      </div>
      {editable && (
        <div className="flex shrink-0 items-center gap-1">
          <button
            type="button"
            data-slot="icon-button"
            aria-label={`Edit ${prompt.name}`}
            onClick={onEdit}
            className="flex size-9 items-center justify-center rounded-lg hover:bg-off-white"
          >
            <Pencil className="size-4" aria-hidden />
          </button>
          <button
            type="button"
            data-slot="icon-button"
            aria-label={`Delete ${prompt.name}`}
            onClick={onDelete}
            className="flex size-9 items-center justify-center rounded-lg hover:bg-off-white"
          >
            <img src={trashIcon} alt="" width={18} height={18} />
          </button>
        </div>
      )}
    </li>
  );
}

// Essay Prompts panel content, shared by the School Details read view and the
// edit form. `editable` hides the Add/Edit/Delete controls for the read view.
export default function EssayPromptsPanel({
  collegeId,
  editable,
}: {
  collegeId: number;
  editable: boolean;
}) {
  const queryClient = useQueryClient();
  const promptsQuery = useListEssayPrompts(collegeId);
  const prompts = promptsQuery.data ?? [];

  const [editing, setEditing] = useState<EssayPrompt | "new" | null>(null);
  const [pendingDelete, setPendingDelete] = useState<EssayPrompt | null>(null);
  const deletePrompt = useDeleteEssayPrompt();

  const refetchPrompts = () =>
    queryClient.invalidateQueries({
      queryKey: getListEssayPromptsQueryKey(collegeId),
    });

  const confirmDelete = () => {
    if (!pendingDelete) return;
    deletePrompt.mutate(
      { id: pendingDelete.id },
      {
        onSuccess: async () => {
          await refetchPrompts();
          setPendingDelete(null);
        },
      },
    );
  };

  return (
    <>
      {promptsQuery.isLoading ? (
        <RowListSkeleton label="Loading essay prompts" />
      ) : promptsQuery.error ? (
        <ErrorMessage
          variant="banner"
          title="Couldn't load essay prompts"
          error={promptsQuery.error}
          onRetry={promptsQuery.refetch}
        />
      ) : prompts.length === 0 ? (
        <p className="font-host text-sm text-dark-greyish-brown">
          No essay prompts yet.
        </p>
      ) : (
        <ul className="flex flex-col gap-3">
          {prompts.map((prompt) => (
            <PromptRow
              key={prompt.id}
              prompt={prompt}
              editable={editable}
              onEdit={() => setEditing(prompt)}
              onDelete={() => {
                deletePrompt.reset();
                setPendingDelete(prompt);
              }}
            />
          ))}
        </ul>
      )}

      {editable && (
        <button
          type="button"
          onClick={() => setEditing("new")}
          className={`${addPromptButtonClassName} w-fit self-start`}
        >
          <Plus className="mr-1 inline size-4" aria-hidden />
          Add Prompt
        </button>
      )}

      {editable && editing && (
        <PromptEditorModal
          collegeId={collegeId}
          prompt={editing === "new" ? null : editing}
          open={true}
          onOpenChange={(open) => !open && setEditing(null)}
          onSaved={refetchPrompts}
        />
      )}

      <ConfirmDialog
        open={pendingDelete != null}
        onOpenChange={(open) => !open && setPendingDelete(null)}
        title="Are you sure you want to delete this prompt?"
        description={`${pendingDelete?.name ?? "This prompt"} will be deleted. Once deleted, this cannot be recovered.`}
        confirmLabel="Delete Prompt"
        pending={deletePrompt.isPending}
        error={deletePrompt.error}
        errorPrefix="Couldn't delete this prompt"
        onConfirm={confirmDelete}
      />
    </>
  );
}
