import { useContext, useState } from "react";
import type { StudentListItem, FetchStudentsParams } from "../api/models";
import { AuthContext } from "../contexts/auth-context";
import { useDebounce } from "../../hooks/use-debounce";
import { ClaimStudentSearchbar, type Grade } from "./claim-student-searchbar";
import { ClaimStudentTable } from "./claim-student-table";
import { InviteUserCard } from "./invite-user-card";
import { useInfiniteStudents } from "./useInfiniteStudents";

export default function SearchStudents() {
  const auth = useContext(AuthContext);
  const counselorID = auth?.counselorID as string;
  const [Input, setInput] = useState("");

  const [grade, setGrade] = useState<Grade>("");
  const params: FetchStudentsParams = { name: Input };
  const {
    students: loadedStudents,
    error,
    isLoading,
    hasMore,
    isLoadingMore,
    loadMore,
  } = useInfiniteStudents(params);

  useDebounce({ Input, setInput });

  let students: StudentListItem[] = loadedStudents;
  // only narrow by grade when one is picked; "All Grades" ("") keeps every result
  if (grade !== "") {
    students = students.filter((student) => student.graduation_year === grade);
  }

  return (
    <div className="flex min-h-full w-full flex-col gap-5 bg-off-white py-12 pr-20 pl-[58px] max-lg:px-6">
      <div className="flex w-full flex-col gap-1 pl-[59px] max-lg:pl-0">
        <h1 className="font-jakarta text-2xl leading-[normal] font-bold text-charcoal">
          Claim &amp; Assign Students
        </h1>
        <p className="font-host text-sm text-dark-greyish-brown">
          Claim existing students into your dashboard or invite new students.
        </p>
      </div>

      <div className="flex w-full flex-col gap-5 pl-[57px] max-lg:pl-0">
        <ClaimStudentSearchbar
          search={Input}
          onSearchChange={setInput}
          grade={grade}
          onGradeChange={setGrade}
        />

        <ClaimStudentTable
          input={Input}
          students={students}
          counselorID={counselorID}
          error={error}
          isLoading={isLoading}
          hasMore={hasMore}
          isLoadingMore={isLoadingMore}
          onLoadMore={loadMore}
        />

        <InviteUserCard />
      </div>
    </div>
  );
}
