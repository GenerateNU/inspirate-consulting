import { useState } from "react";
import { ChevronDown, Folder, Search } from "lucide-react";

import { useListExtracurriculars } from "../api/endpoints";
import type { StudentListItem } from "../api/models";
import { useInfiniteStudents } from "../counselor/useInfiniteStudents";
import { useDebouncedSearch } from "../media/shared/hooks/use-debounced-search";
import { Button } from "@/components/ui/button";
import { AccentCardListSkeleton } from "@/components/loading-skeletons";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible";
import { ErrorMessage } from "@/components/ui/error-message";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";
import ExtracurricularCard from "./ExtracurricularCard";

// one student's folder: a header row that opens to show their extracurricular cards
function StudentFolder({ student }: { student: StudentListItem }) {
  const [open, setOpen] = useState(false);

  const { data, isLoading, error, refetch } = useListExtracurriculars(
    { student_id: student.id },
    { query: { enabled: open } },
  );
  const activities = data ?? [];

  let body;
  if (isLoading) {
    body = (
      <AccentCardListSkeleton
        label="Loading this student's extracurriculars"
        accentClassName="bg-tan"
        minHeightClassName="min-h-[136px]"
      />
    );
  } else if (error) {
    body = (
      <ErrorMessage
        variant="banner"
        title={`Couldn't load ${student.name}'s extracurriculars`}
        error={error}
        onRetry={refetch}
      />
    );
  } else if (activities.length === 0) {
    body = (
      <p className="font-host text-sm text-dark-greyish-brown">
        {student.name} hasn&apos;t added any extracurriculars yet.
      </p>
    );
  } else {
    body = (
      <ul className="flex flex-col gap-4">
        {activities.map((item) => (
          <li key={item.id}>
            <ExtracurricularCard
              item={item}
              to={`/counselor/students/${student.id}/extracurriculars/${item.id}`}
              from="/counselor-extracurriculars"
            />
          </li>
        ))}
      </ul>
    );
  }

  return (
    <Collapsible open={open} onOpenChange={setOpen} asChild>
      <li className="overflow-hidden rounded-lg border border-cream bg-white">
        <CollapsibleTrigger className="flex w-full cursor-pointer items-center gap-4 px-5 py-4 text-left outline-none hover:bg-off-white focus-visible:ring-2 focus-visible:ring-ring/50">
          <span
            aria-hidden="true"
            className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-off-white text-charcoal"
          >
            <Folder className="size-5" strokeWidth={1.75} />
          </span>
          <span className="flex min-w-0 flex-1 flex-col gap-0.5">
            <span className="truncate font-host text-lg text-charcoal">
              {student.name}
            </span>
            {student.graduation_year != null && (
              <span className="font-host text-xs text-dark-greyish-brown">
                Class of {student.graduation_year}
              </span>
            )}
          </span>
          <span
            aria-hidden="true"
            className="flex size-8 shrink-0 items-center justify-center rounded-full border border-greyish-brown text-charcoal"
          >
            <ChevronDown
              className={cn(
                "size-4 transition-transform",
                open && "rotate-180",
              )}
              strokeWidth={2}
            />
          </span>
        </CollapsibleTrigger>
        <CollapsibleContent className="border-t border-cream bg-off-white p-5">
          {body}
        </CollapsibleContent>
      </li>
    </Collapsible>
  );
}

// counselor's "Extracurriculars" page: one folder per assigned student
export default function CounselorExtracurricularsOverview() {
  const [query, setQuery] = useState("");

  const debouncedQuery = useDebouncedSearch(query);

  const { students, isLoading, error, hasMore, isLoadingMore, loadMore } =
    useInfiniteStudents({ name: debouncedQuery, only_mine: true });

  let body;
  if (isLoading) {
    body = (
      <AccentCardListSkeleton
        label="Loading your students"
        accentClassName="bg-cream"
        minHeightClassName="min-h-[72px]"
      />
    );
  } else if (error) {
    body = (
      <ErrorMessage
        variant="banner"
        title="Couldn't load your students"
        error={error}
      />
    );
  } else if (students.length === 0) {
    body = (
      <p className="font-host text-sm text-dark-greyish-brown">
        {debouncedQuery
          ? "No matching students."
          : "You don't have any students yet."}
      </p>
    );
  } else {
    body = (
      <div className="flex flex-col gap-4">
        <ul className="flex flex-col gap-4">
          {students.map((student) => (
            <StudentFolder key={student.id} student={student} />
          ))}
        </ul>
        {hasMore && (
          <Button
            type="button"
            variant="outline"
            className="self-center"
            loading={isLoadingMore}
            onClick={() => void loadMore()}
          >
            Load more
          </Button>
        )}
      </div>
    );
  }

  return (
    <div className="flex min-h-full w-full contain-inline-size flex-col gap-5 bg-off-white py-12 pr-20 pl-[58px] max-lg:px-6">
      <div className="flex w-full flex-col gap-4 pl-[59px] max-lg:pl-0">
        <h1 className="font-jakarta text-2xl leading-[normal] font-bold text-charcoal">
          Extracurriculars
        </h1>
        {/* same pill as the Colleges and Modules page searches */}
        <div className="relative w-full max-w-[500px]">
          <Search
            aria-hidden="true"
            className="pointer-events-none absolute top-1/2 left-3 size-3.5 -translate-y-1/2 text-warm-grey"
            strokeWidth={2}
          />
          <Input
            type="search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search students"
            aria-label="Search students"
            className="h-8 rounded-full border-cream bg-white pr-3 pl-8 font-host text-xs text-charcoal shadow-none placeholder:text-warm-grey md:text-xs"
          />
        </div>
      </div>
      <div className="flex w-full flex-col pl-[57px] max-lg:pl-0">{body}</div>
    </div>
  );
}
