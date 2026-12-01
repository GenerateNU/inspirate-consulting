import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { Search } from "lucide-react";

import { errorMessage } from "../api/client";
import { useListCounselorEssays } from "../api/endpoints";
import type { CounselorEssayListItem } from "../api/models";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible";
import { Input } from "@/components/ui/input";
import Tag, { type TagTone } from "../college/utils/components/tag";
import { formatDate } from "../college/utils/shared";

const statusTone: Record<string, TagTone> = {
  not_started: "grey",
  drafting: "yellow",
  in_review: "blue",
  completed: "green",
  archived: "grey",
};

const statusLabel: Record<string, string> = {
  not_started: "Not Started",
  drafting: "Drafting",
  in_review: "Needs Review",
  completed: "Completed",
  archived: "Archived",
};

// debounces typing into the search box before it hits the query
function useDebouncedValue(value: string, delayMs: number) {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const timer = setTimeout(() => setDebounced(value), delayMs);
    return () => clearTimeout(timer);
  }, [value, delayMs]);
  return debounced;
}

function StudentSection({
  studentId,
  studentName,
  rows,
}: {
  studentId: string;
  studentName: string;
  rows: CounselorEssayListItem[];
}) {
  const [open, setOpen] = useState(true);
  const needsReview = rows.filter((r) => r.status === "in_review").length;

  return (
    <Collapsible open={open} onOpenChange={setOpen} asChild>
      <Card className="gap-0 overflow-hidden py-0">
        <CollapsibleTrigger className="flex w-full cursor-pointer items-center justify-between bg-muted px-6 py-4 text-left hover:bg-accent">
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
        </CollapsibleTrigger>
        <CollapsibleContent className="flex flex-col gap-3 p-6">
          {rows.map((row) => (
            <div
              key={row.essay_id}
              className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-cream bg-white p-4"
            >
              <div className="flex min-w-0 flex-col gap-1">
                <span className="font-medium text-charcoal">
                  {row.prompt_name ?? row.essay_name ?? "Untitled essay"}
                </span>
                {row.due_date && (
                  <span className="text-xs text-dark-greyish-brown">
                    Due {formatDate(row.due_date)}
                  </span>
                )}
              </div>
              <Tag tone={statusTone[row.status] ?? "grey"}>
                {statusLabel[row.status] ?? row.status}
              </Tag>
            </div>
          ))}
        </CollapsibleContent>
      </Card>
    </Collapsible>
  );
}

// Counselor's cross-student essay overview: search, one collapsible section
// per student (name-sorted server-side). No college sub-grouping at this
// level - CounselorEssayListItem doesn't carry college_id, and the per-student
// drill-in (linked from each section header) already groups by college.
export default function CounselorEssays() {
  const [searchInput, setSearchInput] = useState("");
  const query = useDebouncedValue(searchInput, 300);

  const [cursor, setCursor] = useState<string | undefined>(undefined);
  const [rows, setRows] = useState<CounselorEssayListItem[]>([]);

  const essaysQuery = useListCounselorEssays({
    q: query || undefined,
    cursor,
    limit: 50,
  });

  // reset pagination whenever the search term changes
  useEffect(() => {
    setCursor(undefined);
    setRows([]);
  }, [query]);

  useEffect(() => {
    if (!essaysQuery.data) return;
    setRows((current) =>
      cursor == null
        ? (essaysQuery.data.essays ?? [])
        : [...current, ...(essaysQuery.data.essays ?? [])],
    );
    // intentionally keyed on the response, not `cursor` - this only needs to
    // run once per page actually loaded
  }, [essaysQuery.data]);

  const sections: { studentId: string; studentName: string; rows: CounselorEssayListItem[] }[] = [];
  for (const row of rows) {
    const existing = sections.find((s) => s.studentId === row.student_id);
    if (existing) {
      existing.rows.push(row);
    } else {
      sections.push({ studentId: row.student_id, studentName: row.student_name, rows: [row] });
    }
  }

  return (
    <div className="flex-1 bg-muted/40 px-4 py-8">
      <div className="mx-auto flex max-w-5xl flex-col gap-6">
        <div className="flex flex-col gap-4">
          <h1 className="text-3xl font-bold tracking-tight">Essays</h1>
          <div className="relative">
            <Search
              className="absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
              aria-hidden
            />
            <Input
              placeholder="Search students, essays, prompt"
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              className="pl-9"
            />
          </div>
        </div>

        {essaysQuery.error && (
          <p
            role="alert"
            className="rounded-md bg-destructive/10 p-4 text-destructive"
          >
            {errorMessage(essaysQuery.error)}
          </p>
        )}

        {essaysQuery.isLoading && rows.length === 0 ? (
          <p>Loading...</p>
        ) : sections.length === 0 ? (
          <Card className="p-8 text-center text-muted-foreground">
            No essays match this search.
          </Card>
        ) : (
          <div className="flex flex-col gap-4">
            {sections.map((section) => (
              <StudentSection key={section.studentId} {...section} />
            ))}
            {essaysQuery.data?.next_cursor && (
              <Button
                variant="secondary"
                className="self-center"
                disabled={essaysQuery.isFetching}
                onClick={() => setCursor(essaysQuery.data!.next_cursor!)}
              >
                {essaysQuery.isFetching ? "Loading..." : "Load more"}
              </Button>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
