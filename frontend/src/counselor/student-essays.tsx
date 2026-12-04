import { useParams } from "react-router-dom";

import {
  useGetEssayStatusSummary,
  useListCounselorStudents,
} from "../api/endpoints";
import { StatGrid } from "../essays/essay-sections";
import StudentPageHeader from "./student-page-header";
import StudentEssaysPanel from "./student-essays-panel";
import { ErrorMessage } from "@/components/ui/error-message";

export default function StudentEssays() {
  const { studentId = "" } = useParams();

  const summaryQuery = useGetEssayStatusSummary(studentId, {
    query: { enabled: !!studentId },
  });
  const studentsQuery = useListCounselorStudents();

  const student = studentsQuery.data?.find((s) => s.student_id === studentId);
  const summary = summaryQuery.data;

  return (
    // same layout as the counselor's view of a student's college list
    <div className="flex min-h-full w-full flex-col gap-5 bg-off-white py-12 pr-20 pl-[58px] max-lg:px-6">
      <StudentPageHeader
        title={student ? `${student.name}’s Essays` : "Essays"}
        backTo={`/counselor/students/${studentId}`}
      />
      <div className="flex w-full flex-col gap-6 pl-[57px] max-lg:pl-0">
        <ErrorMessage
          variant="banner"
          title="Couldn't load the essay summary"
          error={summaryQuery.error}
          onRetry={summaryQuery.refetch}
        />
        <StatGrid
          loading={summaryQuery.isLoading}
          stats={[
            { label: "Not Started", value: summary?.not_started ?? 0 },
            { label: "In Drafting", value: summary?.drafting ?? 0 },
            {
              label: "Needs Review",
              value: summary?.in_review ?? 0,
              highlight: true,
            },
            { label: "Completed", value: summary?.completed ?? 0 },
          ]}
        />

        <StudentEssaysPanel studentId={studentId} showFilter />
      </div>
    </div>
  );
}
