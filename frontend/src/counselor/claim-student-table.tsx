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

export function ClaimStudentTable({
  input,
  students,
  counselorID,
  error,
  isLoading,
  hasMore,
  isLoadingMore,
  onLoadMore,
}: {
  input: string;
  students: StudentListItem[];
  counselorID: string;
  error: unknown;
  isLoading: boolean;
  hasMore: boolean;
  isLoadingMore: boolean;
  onLoadMore: () => void;
}) {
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
        className={`grid grid-cols-12 items-center border-b border-[#c6c6cd] px-4 pt-4 pb-[17px] ${claimed ? "bg-[rgba(240,244,250,0.7)]" : ""}`}
      >
        {/* select square: filled once the student is claimed */}
        <div className="col-span-1 flex items-center">
          <span
            aria-hidden="true"
            className={`size-4 rounded-[2.5px] ${claimed ? "bg-black" : "border border-[#767676] bg-white"}`}
          />
        </div>

        <p className="col-span-4 font-inter text-base leading-6 font-semibold text-[#171c20]">
          {student.name}
        </p>

        <p className="col-span-2 font-inter text-sm leading-5 text-[#171c20]">
          {gradeLabel(student.graduation_year)}
        </p>

        {/* target pathway column: not set up yet */}
        <div className="col-span-3" />

        <div className="col-span-2 flex justify-end gap-2">
          {claimed ? (
            <>
              <span className="inline-flex h-9 shrink-0 items-center gap-1.5 border border-black bg-black px-[13px] font-inter text-[11px] leading-[14px] font-semibold tracking-[0.44px] text-white">
                Student Claimed
                <Check size={12} aria-hidden="true" />
              </span>
              <Button
                type="button"
                variant="outline"
                onClick={() => setUnclaimTarget(student)}
                className="h-9 gap-1 rounded-none border-danger-stroke bg-white px-[9px] font-inter text-sm leading-5 font-medium tracking-[0.14px] text-danger shadow-none hover:bg-danger/10 hover:text-danger has-[>svg]:px-[9px]"
              >
                <Minus size={10} aria-hidden="true" />
                Unclaim Student
              </Button>
            </>
          ) : (
            <button
              type="button"
              onClick={() => claimStudent(student)}
              className="inline-flex h-9 items-center gap-1 rounded-none border border-[#76777d] bg-white px-[9px] font-inter text-sm leading-5 font-medium tracking-[0.14px] text-[#171c20]"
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
    <div className="min-h-[326px] border border-[#c6c6cd] bg-white p-px">
      <div className="grid grid-cols-12 items-center border-b border-[#c6c6cd] bg-[#eaeef4] px-4 pt-2 pb-[9px] font-inter text-[11px] leading-[14px] font-semibold tracking-[0.55px] text-[#171c20] uppercase">
        <span className="col-span-1 tracking-[0.44px]">Select</span>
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
        <p className="p-4 font-inter text-sm text-[#45464c]">
          Search by name to find students to claim.
        </p>
      )}
      {hasSearch && isLoading && <StudentRowsSkeleton />}
      {hasSearch && studentRows}
      {hasSearch && !isLoading && !error && students.length === 0 && (
        <p className="p-4 font-inter text-sm text-[#45464c]">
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
        pendingLabel="Unclaiming..."
        pending={isUnclaiming}
        onConfirm={() => unclaimTarget && unclaimStudent(unclaimTarget)}
      />
    </div>
  );
}

// rows on the table's 12-column grid, in the table's own cool grey
function StudentRowsSkeleton({ count = 4 }: { count?: number }) {
  const bar = "rounded-none bg-[#eaeef4]";
  return (
    <div role="status" aria-label="Loading students">
      {Array.from({ length: count }, (_, i) => (
        <div
          key={i}
          className="grid grid-cols-12 items-center border-b border-[#c6c6cd] px-4 pt-4 pb-[17px]"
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
            <Skeleton className={`h-9 w-32 ${bar}`} />
          </div>
        </div>
      ))}
    </div>
  );
}
