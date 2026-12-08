import { useState } from "react";
import { Link } from "react-router-dom";
import { useQueries } from "@tanstack/react-query";

import { errorMessage, type ApiError } from "../../api/client";
import {
  getListEssayPromptsQueryOptions,
  useDeleteGlobalCollege,
} from "../../api/endpoints";
import type { GlobalCollege } from "../../api/models";
import { Search } from "lucide-react";
import trashIcon from "@/assets/college/trash.svg";
import { Input } from "@/components/ui/input";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import SchoolCard, {
  SchoolCardListSkeleton,
} from "../utils/components/school-card";
import Tag from "../utils/components/tag";
import { cycleLabel } from "../utils/shared";
import { useCollegeSearch } from "../utils/use-college-search";
import { editorCycleOrder } from "./cycles-editor";
import { primaryButtonClassName } from "./college-details";
import { ErrorMessage } from "@/components/ui/error-message";
import { Spinner } from "@/components/ui/spinner";
import { cn } from "@/lib/utils";

// prompt counts per college, for the "N Essays" badge on each card
function usePromptCounts(collegeIds: number[]) {
  const results = useQueries({
    queries: collegeIds.map((id) => getListEssayPromptsQueryOptions(id)),
  });
  const counts: Record<number, number> = {};
  collegeIds.forEach((id, i) => {
    counts[id] = results[i]?.data?.length ?? 0;
  });
  return counts;
}

// counselor's "Colleges" page: every global college with the cycles it offers, searchable by name or location
export default function CounselorCollegeList() {
  const search = useCollegeSearch();
  const deleteCollege = useDeleteGlobalCollege();
  const [pendingDelete, setPendingDelete] = useState<GlobalCollege | null>(
    null,
  );

  // the full list is alphabetical; search results stay in the backend's best-match-first order
  const colleges = search.searching
    ? search.colleges
    : [...search.colleges].sort((a, b) =>
        a.school_name.localeCompare(b.school_name),
      );
  const promptCounts = usePromptCounts(colleges.map((c) => c.id));

  // the backend refuses (400 "still in use") while any student has the school
  // on their list or has essays for it
  const deleteBlocked =
    (deleteCollege.error as ApiError | null)?.status === 400 &&
    errorMessage(deleteCollege.error).includes("still in use");

  const confirmDelete = () => {
    if (!pendingDelete) return;
    deleteCollege.mutate(
      { id: pendingDelete.id },
      {
        onSuccess: async () => {
          await search.refetch();
          setPendingDelete(null);
        },
      },
    );
  };

  let body;
  if (search.isLoading || (search.searching && search.searchLoading)) {
    body = <SchoolCardListSkeleton label="Loading colleges" />;
  } else if (search.error || (search.searching && search.searchError)) {
    body = (
      <ErrorMessage
        variant="banner"
        title="Couldn't load colleges"
        error={search.error ?? search.searchError}
        onRetry={search.refetch}
      />
    );
  } else if (colleges.length === 0) {
    body = (
      <p className="font-host text-sm text-dark-greyish-brown">
        {search.searching
          ? "No matching colleges."
          : "No colleges yet. Choose Add College to add one."}
      </p>
    );
  } else {
    body = (
      <ul
        className={cn(
          "flex w-full flex-col gap-5 transition-opacity",
          search.pending && "opacity-60",
        )}
      >
        {colleges.map((college) => (
          <SchoolCard
            key={college.id}
            name={college.school_name}
            detailPath={`/counselor-college-list/${college.id}`}
            nameTag={
              <Tag tone="grey">
                {promptCounts[college.id] ?? 0}{" "}
                {promptCounts[college.id] === 1 ? "Essay" : "Essays"}
              </Tag>
            }
            location={college.school_location}
            tags={
              (college.cycles ?? []).length === 0 ? (
                <span className="font-host text-xs text-warm-grey-dark">
                  No application cycles yet
                </span>
              ) : (
                editorCycleOrder
                  .filter((cycle) =>
                    college.cycles?.some((c) => c.cycle === cycle),
                  )
                  .map((cycle) => (
                    <Tag key={cycle} tone="blue">
                      {cycleLabel(cycle)}
                    </Tag>
                  ))
              )
            }
            action={
              <button
                type="button"
                data-slot="icon-button"
                aria-label={`Delete ${college.school_name}`}
                title="Delete college"
                onClick={() => {
                  deleteCollege.reset();
                  setPendingDelete(college);
                }}
                className="flex size-9 shrink-0 items-center justify-center rounded-lg hover:bg-off-white"
              >
                <img src={trashIcon} alt="" width={18} height={18} />
              </button>
            }
          />
        ))}
      </ul>
    );
  }

  return (
    <div className="flex min-h-full w-full flex-col gap-5 bg-off-white py-12 pr-20 pl-[58px] max-lg:px-6">
      <div className="flex w-full flex-wrap items-center gap-4 pl-[59px] max-lg:pl-0">
        <h1 className="min-w-0 flex-1 font-jakarta text-2xl leading-[normal] font-bold text-charcoal">
          Colleges
        </h1>
        {/* same pill as the Modules page search */}
        <div className="relative w-[264px] max-md:w-full">
          {search.pending ? (
            <span className="pointer-events-none absolute top-1/2 left-3 flex -translate-y-1/2">
              <Spinner label="Searching" className="size-3.5 text-warm-grey" />
            </span>
          ) : (
            <Search
              aria-hidden="true"
              className="pointer-events-none absolute top-1/2 left-3 size-3.5 -translate-y-1/2 text-warm-grey"
              strokeWidth={2}
            />
          )}
          <Input
            type="search"
            value={search.query}
            onChange={(e) => search.setQuery(e.target.value)}
            placeholder="Search by name or location"
            aria-label="Search colleges"
            aria-busy={search.pending}
            className="h-8 rounded-full border-cream bg-white pr-3 pl-8 font-host text-xs text-charcoal shadow-none placeholder:text-warm-grey md:text-xs"
          />
        </div>
        <Link
          to="/counselor-college-list/new"
          data-slot="primary-action"
          className={primaryButtonClassName}
        >
          Add College
        </Link>
      </div>
      <div className="flex w-full flex-col pl-[57px] max-lg:pl-0">{body}</div>

      <ConfirmDialog
        open={pendingDelete != null}
        onOpenChange={(open) => !open && setPendingDelete(null)}
        title={`Are you sure you want to delete ${
          pendingDelete?.school_name ?? "this college"
        }?`}
        description="It will be removed from the college list. A school that's on a student's list or has essays can't be deleted."
        error={deleteCollege.error}
        errorPrefix="Couldn't delete"
        errorMessage={
          deleteBlocked
            ? `${pendingDelete?.school_name} is on a student's list or has essays, so it can't be deleted. It can be deleted once no student has it on their list.`
            : null
        }
        confirmDisabled={deleteBlocked}
        confirmLabel="Delete College"
        pending={deleteCollege.isPending}
        onConfirm={confirmDelete}
      />
    </div>
  );
}
