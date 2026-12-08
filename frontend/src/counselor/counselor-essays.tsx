import { useEffect, useRef, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { ChevronDown, Search } from "lucide-react";
import { cn } from "cn";
import { keepPreviousData } from "@tanstack/react-query";

import { useListCounselorEssays } from "../api/endpoints";
import { CurrentUserRole, type CounselorEssayListItem } from "../api/models";
import { useAuthContext } from "../contexts/use-auth-context";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
  collapsibleAnimationClassName,
} from "@/components/ui/collapsible";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { Switch } from "@/components/ui/switch";
import { ErrorMessage } from "@/components/ui/error-message";
import StudentEssaysPanel from "./student-essays-panel";

const SEARCH_PARAM = "q";
const NEEDS_REVIEW_PARAM = "needsReview";
const SEARCH_DEBOUNCE_MS = 300;

function StudentSection({
  studentId,
  studentName,
  rows,
  needsReviewOnly,
}: {
  studentId: string;
  studentName: string;
  rows: CounselorEssayListItem[];
  needsReviewOnly: boolean;
}) {
  const [open, setOpen] = useState(false);
  const [opened, setOpened] = useState(false);
  const needsReview = rows.filter((r) => r.status === "in_review").length;

  return (
    <Collapsible
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        if (next) setOpened(true);
      }}
      asChild
    >
      <Card className="gap-0 overflow-hidden py-0">
        <CollapsibleTrigger className="relative flex w-full cursor-pointer items-center justify-between bg-muted py-4 pr-6 pl-7 text-left hover:bg-accent">
          {needsReview > 0 && (
            <span
              aria-hidden="true"
              className="absolute top-0 bottom-0 left-0 w-1.5 bg-destructive"
            />
          )}
          <div className="flex flex-col gap-0.5">
            <Link
              to={`/counselor/students/${studentId}/essays`}
              className="text-lg font-medium hover:underline"
              onClick={(e) => e.stopPropagation()}
            >
              {studentName}
            </Link>
            <span className="text-xs text-muted-foreground">
              {rows.length} {rows.length === 1 ? "essay" : "essays"}
              {needsReview > 0 && ` · ${needsReview} needing review`}
            </span>
          </div>
          <ChevronDown
            className={cn(
              "size-5 shrink-0 transition-transform duration-250 ease-in-out motion-reduce:transition-none",
              open && "rotate-180",
            )}
            aria-hidden
          />
        </CollapsibleTrigger>
        <CollapsibleContent className={collapsibleAnimationClassName}>
          <div className="flex flex-col gap-6 p-6">
            <StudentEssaysPanel
              studentId={studentId}
              enabled={opened}
              needsReviewOnly={needsReviewOnly}
            />
          </div>
        </CollapsibleContent>
      </Card>
    </Collapsible>
  );
}

// collapsed StudentSection headers while the first page loads
function StudentSectionsSkeleton() {
  return (
    <div
      role="status"
      aria-label="Loading essays"
      className="flex flex-col gap-4"
    >
      {[0, 1, 2].map((i) => (
        <Card key={i} className="gap-0 overflow-hidden py-0">
          <div className="flex flex-col gap-2 py-4 pr-6 pl-7">
            <Skeleton className="h-6 w-44" />
            <Skeleton className="h-3 w-28" />
          </div>
        </Card>
      ))}
    </div>
  );
}

// no college sub-grouping here - the list endpoint doesn't return college_id,
// and the per-student drill-in already groups by college
export default function CounselorEssays() {
  const [searchParams, setSearchParams] = useSearchParams();
  const query = searchParams.get(SEARCH_PARAM) ?? "";
  // reviewing is a counselor's job, so only they get the filter
  const isCounselor = useAuthContext().role === CurrentUserRole.counselor;
  const needsReviewOnly =
    isCounselor && searchParams.get(NEEDS_REVIEW_PARAM) === "true";

  const updateParam = (name: string, value: string | null) => {
    const next = new URLSearchParams(window.location.search);
    if (value) next.set(name, value);
    else next.delete(name);
    setSearchParams(next, { replace: true });
  };

  const [searchInput, setSearchInput] = useState(query);
  const pendingSearchWrite = useRef<ReturnType<typeof setTimeout>>(undefined);
  const handleSearchChange = (value: string) => {
    setSearchInput(value);
    clearTimeout(pendingSearchWrite.current);
    pendingSearchWrite.current = setTimeout(() => {
      pendingSearchWrite.current = undefined;
      updateParam(SEARCH_PARAM, value);
    }, SEARCH_DEBOUNCE_MS);
  };
  useEffect(() => () => clearTimeout(pendingSearchWrite.current), []);

  useEffect(() => {
    if (pendingSearchWrite.current === undefined) setSearchInput(query);
  }, [query]);

  const [cursor, setCursor] = useState<string | undefined>(undefined);
  const [rows, setRows] = useState<CounselorEssayListItem[]>([]);

  const essaysQuery = useListCounselorEssays(
    {
      q: query || undefined,
      // filtered on the server, so essays past the first page are found too
      needs_review: needsReviewOnly || undefined,
      cursor,
      limit: 50,
    },
    // while the next page loads, keep the current one so "Load more" stays put
    { query: { placeholderData: cursor ? keepPreviousData : undefined } },
  );

  // reset pagination whenever the search term or filter changes
  useEffect(() => {
    setCursor(undefined);
    setRows([]);
  }, [query, needsReviewOnly]);

  useEffect(() => {
    if (!essaysQuery.data) return;
    const page = essaysQuery.data.essays ?? [];
    setRows((current) => {
      if (cursor == null) return page;
      const byId = new Map(page.map((row) => [row.essay_id, row]));
      const updated = current.map((row) => byId.get(row.essay_id) ?? row);
      const shown = new Set(current.map((row) => row.essay_id));
      return [...updated, ...page.filter((row) => !shown.has(row.essay_id))];
    });
    // intentionally keyed on the response, not `cursor` - this only needs to
    // run once per page actually loaded
  }, [essaysQuery.data]);

  const sections: {
    studentId: string;
    studentName: string;
    rows: CounselorEssayListItem[];
  }[] = [];
  for (const row of rows) {
    const existing = sections.find((s) => s.studentId === row.student_id);
    if (existing) {
      existing.rows.push(row);
    } else {
      sections.push({
        studentId: row.student_id,
        studentName: row.student_name,
        rows: [row],
      });
    }
  }

  return (
    <div className="flex-1 bg-muted/40 px-4 py-8">
      <div className="mx-auto flex max-w-5xl flex-col gap-6">
        <div className="flex flex-col gap-4">
          <h1 className="text-3xl font-bold tracking-tight">Essays</h1>
          <div className="flex items-center gap-5 max-sm:flex-col max-sm:items-stretch">
            <div className="relative flex-1">
              <Search
                className="absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
                aria-hidden
              />
              <Input
                placeholder="Search students, essays, prompt"
                value={searchInput}
                onChange={(e) => handleSearchChange(e.target.value)}
                className="pl-9"
              />
            </div>
            {isCounselor && (
              <label className="flex shrink-0 cursor-pointer items-center gap-2.5 font-host text-sm text-charcoal select-none">
                <Switch
                  checked={needsReviewOnly}
                  onCheckedChange={(checked) =>
                    updateParam(NEEDS_REVIEW_PARAM, checked ? "true" : null)
                  }
                />
                Needs review
              </label>
            )}
          </div>
        </div>

        <ErrorMessage
          variant="banner"
          title="Couldn't load essays"
          error={essaysQuery.error}
          onRetry={essaysQuery.refetch}
        />

        {essaysQuery.isLoading && rows.length === 0 ? (
          <StudentSectionsSkeleton />
        ) : sections.length === 0 ? (
          <Card className="p-8 text-center text-muted-foreground">
            {needsReviewOnly && !query
              ? "No essays need review."
              : "No essays match this search."}
          </Card>
        ) : (
          <div className="flex flex-col gap-4">
            {sections.map((section) => (
              <StudentSection
                key={section.studentId}
                {...section}
                needsReviewOnly={needsReviewOnly}
              />
            ))}
            {essaysQuery.data?.next_cursor && (
              <Button
                variant="secondary"
                className="self-center"
                loading={essaysQuery.isPlaceholderData}
                onClick={() => setCursor(essaysQuery.data!.next_cursor!)}
              >
                Load more
              </Button>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
