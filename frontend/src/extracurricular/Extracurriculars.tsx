import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { Plus } from "lucide-react";
import {
  getListExtracurricularsQueryKey,
  useDeleteExtracurricular,
  useListExtracurriculars,
} from "../api/endpoints";
import type { Extracurricular } from "../api/models";
import { Button } from "@/components/ui/button";
import ExtracurricularCard from "./ExtracurricularCard";
import { AccentCardListSkeleton } from "@/components/loading-skeletons";
import { ErrorMessage } from "@/components/ui/error-message";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";

export default function Extracurriculars() {
  const queryClient = useQueryClient();
  const { data, isLoading, error, refetch } = useListExtracurriculars();
  const [pendingDelete, setPendingDelete] = useState<Extracurricular | null>(
    null,
  );
  const deleteItem = useDeleteExtracurricular({
    mutation: {
      onSuccess: async () => {
        await queryClient.invalidateQueries({
          queryKey: getListExtracurricularsQueryKey(),
        });
        setPendingDelete(null);
      },
    },
  });
  const list = data ?? [];

  const confirmDelete = () => {
    if (!pendingDelete) return;
    deleteItem.mutate({ id: pendingDelete.id });
  };

  return (
    <div className="flex min-h-full flex-1 contain-inline-size flex-col gap-8 bg-[#fbfaf7] px-6 py-10 font-host-grotesk md:px-[108px] md:py-16">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="font-jakarta text-[30px] font-bold text-charcoal">
          Extracurriculars
        </h1>
        <Button
          asChild
          className="h-auto w-[200px] rounded-lg bg-[#19664c] px-6 py-2 text-sm leading-5 font-normal text-[#fbfaf7] hover:bg-[#19664c]/90 [&_svg:not([class*='size-'])]:size-5"
        >
          <Link to="/extracurriculars/new">
            <Plus aria-hidden="true" />
            Add Extracurricular
          </Link>
        </Button>
      </div>

      {isLoading && (
        <AccentCardListSkeleton
          label="Loading your extracurriculars"
          accentClassName="bg-tan"
          minHeightClassName="min-h-[136px]"
        />
      )}
      <ErrorMessage
        variant="banner"
        title="Couldn't load your extracurriculars"
        error={error}
        onRetry={refetch}
      />
      {!isLoading && !error && list.length === 0 && (
        <p className="font-host text-sm text-dark-greyish-brown">
          No extracurriculars yet.{" "}
          <Link to="/extracurriculars/new" className="underline">
            Add your first one
          </Link>
          .
        </p>
      )}

      {list.length > 0 && (
        <ul className="flex flex-col gap-4">
          {list.map((item) => (
            <li key={item.id}>
              <ExtracurricularCard
                item={item}
                to={`/extracurriculars/${item.id}`}
                onDelete={() => {
                  deleteItem.reset();
                  setPendingDelete(item);
                }}
                deleteDisabled={deleteItem.isPending}
              />
            </li>
          ))}
        </ul>
      )}

      <ConfirmDialog
        open={pendingDelete != null}
        onOpenChange={(open) => !open && setPendingDelete(null)}
        title="Are you sure you want to delete this extracurricular?"
        description={`${pendingDelete?.name ?? "This extracurricular"} and its achievements and notes will be deleted. Once deleted, this cannot be recovered.`}
        error={deleteItem.error}
        errorPrefix="Couldn't delete this extracurricular"
        confirmLabel="Delete Extracurricular"
        pendingLabel="Deleting..."
        pending={deleteItem.isPending}
        onConfirm={confirmDelete}
      />
    </div>
  );
}
