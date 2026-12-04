import { useEffect, useRef, useState } from "react";
import { gradeForGraduationYear } from "@/lib/graduation-year";
import type { StudentListItem } from "../api/models";
import { useAssignCounselor, getFetchStudentsQueryKey } from "../api/endpoints";
import { useQueryClient } from "@tanstack/react-query";
import { Check, Minus, Plus } from "lucide-react";
import { ErrorMessage } from "@/components/ui/error-message";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Skeleton } from "@/components/ui/skeleton";

// how each student year is shown in the Grade Cohort column
const gradeLabel = (graduationYear: number | null) => {
  if (graduationYear === null) return "Not set";
  const grade = gradeForGraduationYear(graduationYear);
  return grade === null ? `Class of ${graduationYear}` : `${grade}th`;
};

interface ClaimStudentTableProps {
  input: string;
  students: StudentListItem[];
  counselorID: string;
  error: unknown;
  isLoading: boolean;
  hasMore: boolean;
  isLoadingMore: boolean;
  onLoadMore: () => void;
}

export function ClaimStudentTable({
  input,
  students,
  counselorID,
  error,
  isLoading,
  hasMore,
  isLoadingMore,
  onLoadMore,
}: ClaimStudentTableProps) {
  const { mutate: assignCounselor, error: claimError } = useAssignCounselor();
  const {
    mutate: unassignCounselor,
    error: unclaimError,
    isPending: isUnclaiming,
  } = useAssignCounselor();
  const queryClient = useQueryClient();
  // claim state changed on this page (student id -> claimed?), so the row updates
  // right away instead of after a refetch
  const [claimOverrides, setClaimOverrides] = useState<Map<string, boolean>>(
    new Map(),
  );
  // student waiting on the unclaim confirmation popup
  const [unclaimTarget, setUnclaimTarget] = useState<StudentListItem | null>(
    null,
  );

  const isClaimed = (student: StudentListItem) =>
    claimOverrides.get(student.id) ?? student.counselor_id === counselorID;

  const setOverride = (studentID: string, claimed: boolean | undefined) =>
    setClaimOverrides((prev) => {
      const next = new Map(prev);
      if (claimed === undefined) next.delete(studentID);
      else next.set(studentID, claimed);
      return next;
    });

  const refetchStudents = () =>
    queryClient.invalidateQueries({ queryKey: getFetchStudentsQueryKey() });

  const claimStudent = (student: StudentListItem) => {
    setOverride(student.id, true);
    assignCounselor(
      { data: { counselor_id: counselorID, user_id: student.user_id } },
      {
        onSuccess: refetchStudents,
        onError: () => setOverride(student.id, undefined),
      },
    );
  };

  // null counselor_id severs the counselor-student link on the backend
  const unclaimStudent = (student: StudentListItem) => {
    unassignCounselor(
      { data: { counselor_id: null, user_id: student.user_id } },
      {
        onSuccess: () => {
          setOverride(student.id, false);
          setUnclaimTarget(null);
          void refetchStudents();
        },
      },
    );
  };

  const studentRows = students.map((student) => {
    const claimed = isClaimed(student);
    return (
      <div
        key={student.id}
        className={`grid grid-cols-12 items-center border-b border-cream px-4 py-3 last:border-b-0 ${claimed ? "bg-off-white/60" : ""}`}
      >
        {/* select square: filled once the student is claimed */}
        <div className="col-span-1 flex items-center">
          <span
            aria-hidden="true"
            className={`size-4 rounded ${claimed ? "bg-dark-green" : "border border-greyish-brown bg-white"}`}
          />
        </div>

        <p className="col-span-4 truncate font-host text-sm font-medium text-charcoal">
          {student.name}
        </p>

        <p className="col-span-2 font-host text-sm text-dark-greyish-brown">
          {gradeLabel(student.graduation_year)}
        </p>

        {/* target pathway column: not set up yet */}
        <div className="col-span-3" />

        <div className="col-span-2 flex flex-wrap justify-end gap-2">
          {claimed ? (
            <>
              <span className="inline-flex shrink-0 items-center gap-1 rounded-full bg-[#e6f5ef] px-2.5 py-1 font-host text-xs leading-none whitespace-nowrap text-[#19664c]">
                Claimed
                <Check size={12} aria-hidden="true" />
              </span>
              <Button
                type="button"
                variant="outline"
                onClick={() => setUnclaimTarget(student)}
                className="h-auto gap-1 rounded-lg border-danger-stroke bg-white px-3 py-1.5 font-host text-xs font-normal text-danger shadow-none hover:bg-danger/10 hover:text-danger"
              >
                <Minus size={10} aria-hidden="true" />
                Unclaim
              </Button>
            </>
          ) : (
            <button
              type="button"
              onClick={() => claimStudent(student)}
              className="inline-flex items-center gap-1 rounded-lg border border-greyish-brown bg-white px-3 py-1.5 font-host text-xs text-charcoal hover:bg-black/5"
            >
              <Plus size={10} aria-hidden="true" />
              Claim Student
            </button>
          )}
        </div>
      </div>
    );
  });

  const hasSearch = input.trim() !== "";

  // infinite scroll: load the next page when the end of the list scrolls into view
  const bottomRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const el = bottomRef.current;
    if (!el || !hasSearch) return;
    const observer = new IntersectionObserver(([entry]) => {
      if (entry.isIntersecting && hasMore && !isLoadingMore) onLoadMore();
    });
    observer.observe(el);
    return () => observer.disconnect();
  }, [hasSearch, hasMore, isLoadingMore, onLoadMore]);

  return (
    <div className="min-h-81.5 overflow-hidden rounded-lg border border-cream bg-white">
      <div className="grid grid-cols-12 items-center border-b border-cream bg-off-white px-4 py-2.5 font-host text-[11px] tracking-wide text-dark-greyish-brown uppercase">
        <span className="col-span-1">Select</span>
        <span className="col-span-4">Student Identifier / ID</span>
        <span className="col-span-2">Grade Cohort</span>
        {/* target pathway column: not set up yet */}
        <span className="col-span-3" />
        <span className="col-span-2 text-right">Assignment Status</span>
      </div>
      <ErrorMessage
        error={claimError}
        prefix="Couldn't claim student"
        className="px-4 pt-3"
      />
      <ErrorMessage
        error={unclaimError}
        prefix="Couldn't unclaim student"
        className="px-4 pt-3"
      />
      {!hasSearch && (
        <p className="p-4 font-host text-sm text-dark-greyish-brown">
          Search by name to find students to claim.
        </p>
      )}
      {hasSearch && isLoading && <StudentRowsSkeleton />}
      {hasSearch && studentRows}
      {hasSearch && !isLoading && !error && students.length === 0 && (
        <p className="p-4 font-host text-sm text-dark-greyish-brown">
          No students match &ldquo;{input.trim()}&rdquo;.
        </p>
      )}
      {hasSearch && (
        <ErrorMessage
          variant="banner"
          title="Couldn't load students"
          error={error}
          className="m-4 w-auto"
        />
      )}
      {hasSearch && isLoadingMore && <StudentRowsSkeleton count={2} />}
      <div ref={bottomRef} />
      <ConfirmDialog
        open={unclaimTarget !== null}
        onOpenChange={(open) => {
          if (!open) setUnclaimTarget(null);
        }}
        title={`Unclaim ${unclaimTarget?.name ?? "this student"}?`}
        description="They will be removed from your dashboard and can be claimed by any counselor."
        confirmLabel="Unclaim Student"
        pending={isUnclaiming}
        onConfirm={() => unclaimTarget && unclaimStudent(unclaimTarget)}
      />
    </div>
  );
}

// rows on the table's 12-column grid
function StudentRowsSkeleton({ count = 4 }: { count?: number }) {
  const bar = "rounded-md bg-cream";
  return (
    <div role="status" aria-label="Loading students">
      {Array.from({ length: count }, (_, i) => (
        <div
          key={i}
          className="grid grid-cols-12 items-center border-b border-cream px-4 py-3"
        >
          <div className="col-span-1">
            <Skeleton className={`size-4 ${bar}`} />
          </div>
          <div className="col-span-4">
            <Skeleton className={`h-5 w-40 ${bar}`} />
          </div>
          <div className="col-span-2">
            <Skeleton className={`h-4 w-12 ${bar}`} />
          </div>
          <div className="col-span-3" />
          <div className="col-span-2 flex justify-end">
            <Skeleton className={`h-7 w-24 ${bar}`} />
          </div>
        </div>
      ))}
    </div>
  );
}
