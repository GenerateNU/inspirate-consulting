import { ChevronLeft, ChevronRight } from "lucide-react";

import type { CounselorListItem, StudentListItem } from "../api/models";
import { ErrorMessage } from "@/components/ui/error-message";
import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";
import { gradeForGraduationYear } from "@/lib/graduation-year";

// how each student's year is shown in the Grade cohort column
const gradeLabel = (graduationYear: number | null) => {
  if (graduationYear === null) return "Not set";
  const grade = gradeForGraduationYear(graduationYear);
  return grade === null ? `Class of ${graduationYear}` : `${grade}th`;
};

// counselor pills cycle through the hi-fi's three tints, so each counselor keeps one color
const pillColors = [
  "bg-[#e7edef] text-[#415763]",
  "bg-[#e6f5ef] text-[#19664c]",
  "bg-[#f8efe4] text-[#786246]",
];

// shared column widths for the header, rows and loading rows
const rowClassName = "grid grid-cols-12 items-center gap-4 px-6";

interface ManageStudentsTableProps {
  students: StudentListItem[];
  counselors: CounselorListItem[];
  isLoading: boolean;
  error: unknown;
  emptyMessage: string;
  onReassign: (student: StudentListItem) => void;
  page: number;
  hasPrevious: boolean;
  hasNext: boolean;
  onPrevious: () => void;
  onNext: () => void;
}

export function ManageStudentsTable({
  students,
  counselors,
  isLoading,
  error,
  emptyMessage,
  onReassign,
  page,
  hasPrevious,
  hasNext,
  onPrevious,
  onNext,
}: ManageStudentsTableProps) {
  let body;
  if (isLoading) {
    body = <StudentRowsSkeleton />;
  } else if (error) {
    body = (
      <ErrorMessage
        variant="banner"
        title="Couldn't load students"
        error={error}
        className="m-4 w-auto"
      />
    );
  } else if (students.length === 0) {
    body = (
      <p className="px-6 py-5 font-host text-sm text-dark-greyish-brown">
        {emptyMessage}
      </p>
    );
  } else {
    body = (
      <ul>
        {students.map((student) => {
          const counselorIndex = counselors.findIndex(
            (c) => c.id === student.counselor_id,
          );
          const counselor = counselors[counselorIndex];
          return (
            <li
              key={student.id}
              className={cn(rowClassName, "border-b border-cream py-3.5")}
            >
              <span className="col-span-4 truncate font-host text-sm text-charcoal">
                {student.name}
              </span>
              <span className="col-span-3 font-host text-sm text-dark-greyish-brown">
                {gradeLabel(student.graduation_year)}
              </span>
              <span className="col-span-3">
                {counselor ? (
                  <span
                    className={cn(
                      "rounded-full px-2 py-1 font-host text-xs whitespace-nowrap",
                      pillColors[counselorIndex % pillColors.length],
                    )}
                  >
                    {counselor.name}
                  </span>
                ) : (
                  <span className="font-host text-xs text-warm-grey">
                    {student.counselor_id ? "" : "Unassigned"}
                  </span>
                )}
              </span>
              <span className="col-span-2">
                <button
                  type="button"
                  onClick={() => onReassign(student)}
                  className="rounded-lg border border-greyish-brown bg-white px-5 py-1.5 font-host text-xs text-charcoal hover:bg-black/5"
                >
                  {student.counselor_id ? "Reassign" : "Assign"}
                </button>
              </span>
            </li>
          );
        })}
      </ul>
    );
  }

  return (
    <div className="overflow-hidden rounded-lg border border-cream bg-white shadow-card">
      <div
        className={cn(
          rowClassName,
          "border-b border-cream bg-off-white py-3 font-host text-xs text-dark-greyish-brown",
        )}
      >
        <span className="col-span-4">Student</span>
        <span className="col-span-3">Grade cohort</span>
        <span className="col-span-3">Counselor</span>
        <span className="col-span-2">Assignment status</span>
      </div>

      {body}

      <nav
        aria-label="Student pages"
        className="flex items-center justify-center gap-3 py-4"
      >
        <button
          type="button"
          aria-label="Previous page"
          onClick={onPrevious}
          disabled={!hasPrevious}
          className="flex size-8 items-center justify-center rounded-full border border-greyish-brown bg-[#f1ebe1] text-charcoal hover:bg-[#e8dfd1] disabled:cursor-not-allowed disabled:opacity-40"
        >
          <ChevronLeft className="size-4" strokeWidth={2} />
        </button>
        <span
          aria-current="page"
          className="flex h-8 min-w-9 items-center justify-center rounded-lg bg-dark-green px-3 font-host text-xs text-white"
        >
          {page}
        </span>
        <button
          type="button"
          aria-label="Next page"
          onClick={onNext}
          disabled={!hasNext}
          className="flex size-8 items-center justify-center rounded-full border border-greyish-brown bg-white text-charcoal hover:bg-black/5 disabled:cursor-not-allowed disabled:opacity-40"
        >
          <ChevronRight className="size-4" strokeWidth={2} />
        </button>
      </nav>
    </div>
  );
}

function StudentRowsSkeleton() {
  return (
    <div role="status" aria-label="Loading students">
      {Array.from({ length: 5 }, (_, i) => (
        <div key={i} className={cn(rowClassName, "border-b border-cream py-4")}>
          <Skeleton className="col-span-4 h-4 w-40 rounded-md bg-cream" />
          <Skeleton className="col-span-3 h-4 w-10 rounded-md bg-cream" />
          <Skeleton className="col-span-3 h-5 w-24 rounded-full bg-cream" />
          <Skeleton className="col-span-2 h-7 w-20 rounded-lg bg-cream" />
        </div>
      ))}
    </div>
  );
}
