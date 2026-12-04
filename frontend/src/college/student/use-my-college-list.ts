import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";

import {
  useListPersonalCollegeApplications,
  useListGlobalColleges,
  useCreatePersonalCollegeApplication,
  useUpdatePersonalCollegeApplication,
  useDeletePersonalCollegeApplication,
  useGetEssaysFromStudent,
  getGetEssaysFromStudentQueryKey,
} from "../../api/endpoints";
import {
  CreatePersonalCollegeApplicationRequestBodyApplicationType as ApplicationType,
  CreatePersonalCollegeApplicationRequestBodyCategory as Category,
  UpdatePersonalCollegeApplicationRequestBodyApplicationStatus as ApplicationStatus,
  UpdatePersonalCollegeApplicationRequestBodyInterest as Interest,
  type GlobalCollege,
  type PersonalCollegeApplication,
} from "../../api/models";
import { useAuthContext } from "@/contexts/use-auth-context";
import { sortApplications, type SortKey } from "../utils/sort-applications";

// one school picked in the Add School modal
export interface NewSchool {
  globalCollegeId: number;
  applicationType: ApplicationType;
  category: Category;
  interest: Interest | null;
}

// all of My List's data, page state, and changes
// the page only renders what this returns
export function useMyCollegeList() {
  const [sortKey, setSortKey] = useState<SortKey>("deadline");
  // the application waiting on the remove confirmation
  const [pendingRemoval, setPendingRemoval] =
    useState<PersonalCollegeApplication | null>(null);

  // only students have a list; a counselor calling this without student_id gets a 400
  const { role, studentID } = useAuthContext();
  const isStudent = role === "student";
  const queryClient = useQueryClient();

  // the essays that go with the school waiting on the remove confirmation,
  // so the confirmation can say they'll be removed too
  const pendingRemovalEssays = useGetEssaysFromStudent(
    studentID ?? "",
    { college_id: pendingRemoval?.global_college_id },
    { query: { enabled: !!studentID && pendingRemoval != null } },
  );
  const essaysRemovedWithSchool = (
    pendingRemovalEssays.data?.essays ?? []
  ).filter((essay) => essay.status !== "archived");

  const {
    data: applicationsData,
    error,
    isLoading,
    refetch,
  } = useListPersonalCollegeApplications(undefined, {
    query: { enabled: isStudent },
  });

  const {
    data: collegesData,
    isLoading: collegesLoading,
    error: collegesError,
    refetch: refetchColleges,
  } = useListGlobalColleges();

  const createApplication = useCreatePersonalCollegeApplication();
  const updateApplication = useUpdatePersonalCollegeApplication();
  const deleteApplication = useDeletePersonalCollegeApplication();
  const [adding, setAdding] = useState(false);
  const [addError, setAddError] = useState<unknown>(null);

  const applications: PersonalCollegeApplication[] = applicationsData ?? [];
  const colleges: GlobalCollege[] = collegesData ?? [];

  const collegeById = new Map(colleges.map((college) => [college.id, college]));

  const collegeName = (app: PersonalCollegeApplication) =>
    collegeById.get(app.global_college_id)?.school_name ?? "Unknown college";

  const sorted = sortApplications(applications, sortKey, collegeById);

  // saves every school picked in the Add School modal. Create doesn't take
  // interest, so a picked interest is set with a follow-up update.
  // returns the schools that failed so the modal can keep them selected
  const addSchools = async (schools: NewSchool[]): Promise<NewSchool[]> => {
    setAdding(true);
    setAddError(null);
    const failed: NewSchool[] = [];

    for (const school of schools) {
      try {
        const created = await createApplication.mutateAsync({
          data: {
            global_college_id: school.globalCollegeId,
            application_type: school.applicationType,
            category: school.category,
          },
        });
        if (school.interest) {
          await updateApplication.mutateAsync({
            id: created.id,
            data: {
              global_college_id: school.globalCollegeId,
              application_type: school.applicationType,
              category: school.category,
              interest: school.interest,
              application_status: ApplicationStatus.not_started,
            },
          });
        }
      } catch (err) {
        failed.push(school);
        setAddError(err);
      }
    }

    await refetch();
    setAdding(false);
    return failed;
  };

  const confirmRemoval = () => {
    if (!pendingRemoval) return;
    deleteApplication.mutate(
      { id: pendingRemoval.id },
      {
        onSuccess: async () => {
          await refetch();
          setPendingRemoval(null);
          // the school's essays were removed with it
          if (studentID) {
            void queryClient.invalidateQueries({
              queryKey: getGetEssaysFromStudentQueryKey(studentID),
            });
          }
        },
      },
    );
  };

  return {
    // loading the list
    isStudent,
    isLoading: isStudent && (isLoading || collegesLoading),
    // the list needs both the student's applications and the colleges' names
    error: error ?? collegesError,
    refetch: () => Promise.all([refetch(), refetchColleges()]),

    // what's on the list
    applications: sorted,
    colleges,
    collegeById,
    collegeName,
    addedCollegeIds: new Set(applications.map((app) => app.global_college_id)),

    // sorting
    sortKey,
    setSortKey,

    // add school modal
    addSchools,
    adding,
    addError,

    // remove confirmation
    pendingRemoval,
    requestRemoval: (app: PersonalCollegeApplication) => {
      deleteApplication.reset();
      setPendingRemoval(app);
    },
    cancelRemoval: () => setPendingRemoval(null),
    // null while the school's essays are still loading
    essaysRemovedWithSchool: pendingRemovalEssays.isSuccess
      ? essaysRemovedWithSchool
      : null,
    confirmRemoval,
    removing: deleteApplication.isPending,
    removeError: deleteApplication.error,
  };
}
