import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { useQueryClient } from "@tanstack/react-query";
import {
  getGetCurrentUserQueryKey,
  useGetCurrentUser,
  useLoginUser,
  useResetUserPassword,
  useUpdateStudent,
} from "../api/endpoints";
import type { SessionUser } from "../api/models";
import { graduationYearOptions } from "@/lib/graduation-year";
import { ErrorMessage } from "@/components/ui/error-message";
import { SelectField } from "@/profile/components/select-field";
import { TextField } from "@/profile/components/text-field";
import { isGpaInput } from "@/profile/profile-form-values";
import { AuthButton, AuthCard, AuthFooter } from "@/login/auth-card";

// Mirrors the backend's passwordclient.Validate rules, so users see what's
// wrong instead of a generic 422.
const PASSWORD_MIN_LENGTH = 8;

const passwordProblem = (password: string): string | undefined => {
  const missing = [
    !/\d/.test(password) && "a number",
    !/\p{Lu}/u.test(password) && "an uppercase letter",
    !/\p{Ll}/u.test(password) && "a lowercase letter",
  ].filter(Boolean);
  const tooShort = password.length < PASSWORD_MIN_LENGTH;
  if (!tooShort && missing.length === 0) return undefined;

  const problems: string[] = [];
  if (tooShort) problems.push(`be at least ${PASSWORD_MIN_LENGTH} characters`);
  if (missing.length > 0) problems.push(`include ${missing.join(", ")}`);
  return `Password must ${problems.join(" and ")}.`;
};

// Reached from the onboarding email, from forgot password, or via the
// auth-context redirect gate once a user logs in with a temp password.
export default function ClaimAccount() {
  const navigate = useNavigate();
  const [studentID, setStudentID] = useState<string | null>(null);

  const handleActivated = (session: SessionUser) => {
    if (session.student_id) {
      setStudentID(session.student_id);
    } else {
      void navigate("/counselor", { replace: true });
    }
  };

  if (studentID) {
    return <ProfileDetails studentID={studentID} />;
  }
  return <ActivateAccount onActivated={handleActivated} />;
}

function ActivateAccount({
  onActivated,
}: {
  onActivated: (session: SessionUser) => void;
}) {
  const { data: currentUser } = useGetCurrentUser();
  const queryClient = useQueryClient();

  const [email, setEmail] = useState<string | null>(null);
  const [tempPassword, setTempPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [passwordError, setPasswordError] = useState<string>();
  const [error, setError] = useState<unknown>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const { mutateAsync: loginUser } = useLoginUser();
  const { mutateAsync: resetPassword } = useResetUserPassword();

  const emailValue = email ?? currentUser?.email ?? "";

  const handleSubmit = async (event: React.SubmitEvent<HTMLElement>) => {
    event.preventDefault();
    setError(null);
    const problem = passwordProblem(newPassword);
    setPasswordError(problem);
    if (problem) return;
    setIsSubmitting(true);
    try {
      await loginUser({ data: { email: emailValue, password: tempPassword } });
      await resetPassword({ data: { new_password: newPassword } });
      // Resetting the password revokes the session, so log in again with the
      // new password before continuing.
      const session = await loginUser({
        data: { email: emailValue, password: newPassword },
      });
      // The AuthProvider must see reset_time=null before we move on, or its
      // redirect gate sends the user back here.
      await queryClient.invalidateQueries({
        queryKey: getGetCurrentUserQueryKey(),
      });
      onActivated(session);
    } catch (err) {
      setError(err);
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <AuthCard title="Activate Your Account">
      <form onSubmit={handleSubmit} className="flex flex-col gap-[30px]">
        <div className="flex flex-col gap-[30px]">
          <TextField
            label="Email"
            type="email"
            autoComplete="email"
            placeholder="example@email.com"
            value={emailValue}
            onChange={setEmail}
            disabled={!!currentUser}
            required
          />
          <TextField
            label="Temporary Password"
            description="Your temporary password can be found in your onboarding email"
            type="password"
            autoComplete="one-time-code"
            value={tempPassword}
            onChange={setTempPassword}
            required
          />
          <TextField
            label="New Password"
            description="Must be at least 8 characters including 1 number, 1 capital letter, and 1 lowercase letter"
            type="password"
            autoComplete="new-password"
            value={newPassword}
            onChange={(value) => {
              setNewPassword(value);
              if (passwordError) setPasswordError(passwordProblem(value));
            }}
            error={passwordError}
            required
          />
        </div>
        <div className="flex flex-col gap-[18px]">
          <AuthButton type="submit" disabled={isSubmitting}>
            {isSubmitting ? "Activating..." : "Continue"}
          </AuthButton>
          <ErrorMessage prefix="Couldn't activate your account" error={error} />
          <AuthFooter />
        </div>
      </form>
    </AuthCard>
  );
}

const yearOptions = () =>
  graduationYearOptions().map(({ value, label }) => ({
    value: String(value),
    label,
  }));

const isValidGpa = (text: string, max: number) => {
  const gpa = Number(text);
  return Number.isFinite(gpa) && gpa >= 0 && gpa <= max;
};

const optional = (text: string) => text.trim() || undefined;

function ProfileDetails({ studentID }: { studentID: string }) {
  const navigate = useNavigate();
  const [highSchool, setHighSchool] = useState("");
  const [graduationYear, setGraduationYear] = useState("");
  const [gpa, setGpa] = useState("");
  const [weightedGpa, setWeightedGpa] = useState("");
  const [major, setMajor] = useState("");
  const [gpaError, setGpaError] = useState<string>();
  const [weightedGpaError, setWeightedGpaError] = useState<string>();

  const { mutate: updateStudent, isPending, error } = useUpdateStudent();

  const handleSubmit = (event: React.SubmitEvent<HTMLElement>) => {
    event.preventDefault();
    const gpaInvalid = gpa !== "" && !isValidGpa(gpa, 4);
    const weightedGpaInvalid =
      weightedGpa !== "" && !isValidGpa(weightedGpa, 5);
    setGpaError(gpaInvalid ? "Enter a GPA between 0 and 4." : undefined);
    setWeightedGpaError(
      weightedGpaInvalid ? "Enter a weighted GPA between 0 and 5." : undefined,
    );
    if (gpaInvalid || weightedGpaInvalid) return;
    updateStudent(
      {
        id: studentID,
        data: {
          high_school: optional(highSchool),
          graduation_year: graduationYear ? Number(graduationYear) : undefined,
          gpa: gpa ? Number(gpa) : undefined,
          weighted_gpa: weightedGpa ? Number(weightedGpa) : undefined,
          intended_major: optional(major),
        },
      },
      { onSuccess: () => void navigate("/student-tasks", { replace: true }) },
    );
  };

  return (
    <AuthCard title="Profile Details">
      <form onSubmit={handleSubmit} className="flex flex-col gap-[34px]">
        <div className="flex flex-col gap-4">
          <TextField
            label="High School"
            placeholder="Brookline High School"
            value={highSchool}
            onChange={setHighSchool}
          />
          <div className="grid grid-cols-2 gap-4">
            <SelectField
              label="Graduation Year"
              placeholder="Select year"
              value={graduationYear}
              onChange={setGraduationYear}
              options={yearOptions()}
            />
            <TextField
              label="Unweighted GPA (out of 4)"
              type="number"
              inputMode="decimal"
              min={0}
              max={4}
              step={0.01}
              placeholder="3.8"
              value={gpa}
              onChange={(text) => {
                if (isGpaInput(text)) setGpa(text);
              }}
              error={gpaError}
            />
          </div>
          <TextField
            label="Weighted GPA (out of 5)"
            type="number"
            inputMode="decimal"
            min={0}
            max={5}
            step={0.01}
            placeholder="4.2"
            value={weightedGpa}
            onChange={(text) => {
              if (isGpaInput(text)) setWeightedGpa(text);
            }}
            error={weightedGpaError}
          />
          <TextField label="Intended Major" value={major} onChange={setMajor} />
        </div>
        <div className="flex flex-col gap-[18px]">
          <AuthButton type="submit" loading={isPending}>
            Continue
          </AuthButton>
          <ErrorMessage prefix="Couldn't save your profile" error={error} />
        </div>
      </form>
    </AuthCard>
  );
}
