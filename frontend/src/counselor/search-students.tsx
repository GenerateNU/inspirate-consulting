import { useState } from "react";
import { keepPreviousData } from "@tanstack/react-query";

import { useFetchStudents } from "../api/endpoints";
import type { StudentListItem } from "../api/models";
import { useDebouncedSearch } from "../media/shared/hooks/use-debounced-search";
import { ClaimStudentSearchbar, type Grade } from "./claim-student-searchbar";
import { useAllCounselors } from "./hooks/use-all-counselors";
import { InviteUserCard } from "./invite-user-card";
import { ManageStudentsTable } from "./manage-students-table";
import ReassignCounselorDialog from "./reassign-counselor-dialog";

// the endpoint allows at most 10 students per page
const PAGE_SIZE = 10;

// counselor's "Manage Students" page: every student, who they're assigned to, and reassigning them
export default function SearchStudents() {
  const [search, setSearch] = useState("");
  const debouncedSearch = useDebouncedSearch(search);
  const [grade, setGrade] = useState<Grade>("");

  const [pageCursors, setPageCursors] = useState<(string | undefined)[]>([
    undefined,
  ]);
  const [pageIndex, setPageIndex] = useState(0);

  const studentsQuery = useFetchStudents(
    {
      name: debouncedSearch,
      graduation_year: grade === "" ? undefined : grade,
      cursor: pageCursors[pageIndex],
      limit: PAGE_SIZE,
    },

    { query: { placeholderData: keepPreviousData } },
  );
  const nextCursor = studentsQuery.data?.next_cursor ?? null;

  const counselorsQuery = useAllCounselors();
  const [reassigning, setReassigning] = useState<StudentListItem | null>(null);

  const backToFirstPage = () => {
    setPageCursors([undefined]);
    setPageIndex(0);
  };
  const changeSearch = (text: string) => {
    setSearch(text);
    backToFirstPage();
  };
  const changeGrade = (next: Grade) => {
    setGrade(next);
    backToFirstPage();
  };

  const goToNextPage = () => {
    if (!nextCursor) return;
    setPageCursors((cursors) => [
      ...cursors.slice(0, pageIndex + 1),
      nextCursor,
    ]);
    setPageIndex(pageIndex + 1);
  };

  const students = studentsQuery.data?.students ?? [];

  let emptyMessage = "No students yet.";
  if (debouncedSearch) emptyMessage = `No students match “${debouncedSearch}”.`;
  else if (grade !== "") emptyMessage = "No students in that grade.";

  return (
    <div className="flex min-h-full w-full flex-col gap-5 bg-off-white py-12 pr-20 pl-[58px] max-lg:px-6">
      <h1 className="pl-[59px] font-jakarta text-2xl leading-[normal] font-bold text-charcoal max-lg:pl-0">
        Manage Students
      </h1>

      <div className="flex w-full flex-col gap-5 pl-[57px] max-lg:pl-0">
        <ClaimStudentSearchbar
          search={search}
          onSearchChange={changeSearch}
          grade={grade}
          onGradeChange={changeGrade}
        />

        <ManageStudentsTable
          students={students}
          counselors={counselorsQuery.data ?? []}
          isLoading={studentsQuery.isLoading}
          error={studentsQuery.error}
          emptyMessage={emptyMessage}
          onReassign={setReassigning}
          page={pageIndex + 1}
          hasPrevious={pageIndex > 0}
          hasNext={nextCursor !== null && !studentsQuery.isPlaceholderData}
          onPrevious={() => setPageIndex(pageIndex - 1)}
          onNext={goToNextPage}
        />

        <InviteUserCard />
      </div>

      <ReassignCounselorDialog
        key={reassigning?.id ?? "none"}
        student={reassigning}
        counselors={counselorsQuery.data ?? []}
        onClose={() => setReassigning(null)}
      />
    </div>
  );
}
