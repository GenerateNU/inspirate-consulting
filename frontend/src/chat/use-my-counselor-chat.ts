import { useGetCounselor, useGetStudent } from "../api/endpoints";
import { useAuthContext } from "../contexts/use-auth-context";

// The chat path for the signed-in student's counselor: /chats/{counselor's user id}.
export function useMyCounselorChat({ enabled = true } = {}) {
  const { studentID } = useAuthContext();

  const student = useGetStudent(studentID ?? "", {
    query: { enabled: enabled && !!studentID },
  });

  const counselorId = student.data?.counselor_id ?? "";
  const counselor = useGetCounselor(counselorId, {
    query: { enabled: enabled && counselorId !== "" },
  });

  const counselorUserId = counselor.data?.user_id;
  return {
    path: counselorUserId ? `/chats/${counselorUserId}` : "/chats",
    isLoading: student.isLoading || counselor.isLoading,
  };
}
