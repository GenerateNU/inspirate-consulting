import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { useAssignCounselor, useCreateUser } from "../api/endpoints";
import { CreateUserInputBodyRole } from "../api/models";
import { Button } from "@/components/ui/button";
import { ErrorMessage } from "@/components/ui/error-message";
import { useAllCounselors } from "@/counselor/hooks/use-all-counselors";
import { cn } from "@/lib/utils";
import { SelectField } from "@/profile/components/select-field";
import { TextField } from "@/profile/components/text-field";

const tabs = [
  { role: CreateUserInputBodyRole.student, label: "Student" },
  { role: CreateUserInputBodyRole.counselor, label: "Counselor" },
];

interface InviteUserFormProps {
  // called by Cancel; without it Cancel goes back a page
  onClose?: () => void;
}

// the invite card on its own, so it can sit on a page or in a popup
export function InviteUserForm({ onClose }: InviteUserFormProps) {
  const navigate = useNavigate();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [role, setRole] = useState<CreateUserInputBodyRole>(
    CreateUserInputBodyRole.student,
  );
  const [counselorId, setCounselorId] = useState("");
  const [status, setStatus] = useState("");
  // set when the account was created but the sign-in email couldn't be sent
  const [tempPassword, setTempPassword] = useState<string | null>(null);

  const { mutate, error, isPending, reset } = useCreateUser();
  const assign = useAssignCounselor();
  // the endpoint caps a page at 10, so load every page
  const { data: counselors } = useAllCounselors();
  const counselorOptions = (counselors ?? []).map((c) => ({
    value: c.id,
    label: c.name,
  }));

  const isStudent = role === CreateUserInputBodyRole.student;

  // drop the last result's message and error
  // the temp password stays until the next submit, since it's the only copy
  const clearMessages = () => {
    if (!tempPassword) setStatus("");
    reset();
    assign.reset();
  };

  // empty form for the next invite. Role and counselor are kept,
  // since counselors often invite several students in a row
  const startAnother = () => {
    setName("");
    setEmail("");
    setStatus("");
    setTempPassword(null);
    reset();
    assign.reset();
  };

  const switchTab = (next: CreateUserInputBodyRole) => {
    setRole(next);
    clearMessages();
  };

  const handleCancel = () => (onClose ? onClose() : navigate(-1));

  const handleSubmit = (event: React.SubmitEvent<HTMLElement>) => {
    event.preventDefault();
    setStatus("");
    setTempPassword(null);
    assign.reset();
    mutate(
      { data: { name, email, role } },
      {
        onSuccess: (data) => {
          // the designated counselor is set with its own call once the
          // student exists
          if (isStudent && counselorId && data.user) {
            assign.mutate({
              data: { counselor_id: counselorId, user_id: data.user.id },
            });
          }
          if (data.email_sent) {
            setStatus(
              `Created user ${name}. An email with sign-in instructions has been sent to ${email}.`,
            );
            return;
          }
          setStatus(
            `Created user ${name}, but the sign-in email to ${email} couldn't be sent. Give them this temporary password so they can sign in:`,
          );
          setTempPassword(data.temp_password ?? null);
        },
      },
    );
  };

  return (
    <div className="flex w-full max-w-[1030px] flex-col gap-3 rounded-lg border border-cream bg-white p-6 shadow-card">
      <h1 className="font-jakarta text-2xl font-bold text-charcoal">
        Send Account Invitation
      </h1>
      <p className="font-host text-sm leading-5 text-charcoal">
        Dispatch a temporary log in link allowing invitee to register and link
        directly to the Inspirate Consulting Hub.
      </p>

      <div
        role="tablist"
        aria-label="Invite type"
        className="flex gap-6 border-b border-cream"
      >
        {tabs.map((tab) => {
          const active = tab.role === role;
          return (
            <button
              key={tab.role}
              type="button"
              role="tab"
              // data-slot opts out of the global plain-button border and rounding
              data-slot="tab"
              aria-selected={active}
              onClick={() => switchTab(tab.role)}
              className={cn(
                "-mb-px border-b-2 px-1 py-3 font-host text-base leading-5 outline-none focus-visible:ring-2 focus-visible:ring-dark-green/30",
                active
                  ? "border-mint text-dark-green"
                  : "border-transparent text-dark-greyish-brown hover:text-charcoal",
              )}
            >
              {tab.label}
            </button>
          );
        })}
      </div>

      {/* change events bubble, so this runs when any field is edited */}
      <form
        onSubmit={handleSubmit}
        onChange={clearMessages}
        className="flex flex-col gap-3"
      >
        <div className="flex flex-col rounded-md border border-cream bg-white p-6 shadow-card">
          <section className="flex flex-col gap-4 p-6">
            <h2 className="pb-1 font-jakarta text-xl font-medium text-charcoal">
              Invitee Identity
            </h2>
            <div className="grid grid-cols-1 gap-x-16 gap-y-4 md:grid-cols-2">
              <TextField
                label="Full name"
                placeholder={isStudent ? "e.g. Risha Jones" : "e.g. Jordan Lee"}
                value={name}
                onChange={setName}
                required
              />
              <TextField
                label="Email address"
                type="email"
                placeholder={
                  isStudent ? "student@email.com" : "counselor@inspirate.com"
                }
                value={email}
                onChange={setEmail}
                required
              />
            </div>
          </section>
          {isStudent && (
            <section className="flex flex-col gap-4 p-6">
              <h2 className="pb-1 font-jakarta text-xl font-medium text-charcoal">
                Advising Details
              </h2>
              <div className="grid grid-cols-1 gap-x-16 md:grid-cols-2">
                <SelectField
                  label="Designated counselor"
                  placeholder="Select a counselor"
                  value={counselorId}
                  onChange={setCounselorId}
                  options={counselorOptions}
                />
              </div>
            </section>
          )}
        </div>

        {status && !tempPassword && (
          <p className="font-host text-sm text-dark-greyish-brown">{status}</p>
        )}
        {tempPassword && (
          <ErrorMessage
            variant="banner"
            title="Email not sent"
            message={
              <>
                {status}{" "}
                <code className="rounded bg-white px-1 font-mono select-all">
                  {tempPassword}
                </code>
              </>
            }
          />
        )}
        <ErrorMessage
          variant="banner"
          title="Couldn't create the user"
          error={error}
        />
        <ErrorMessage
          variant="banner"
          title="The user was created, but the counselor couldn't be assigned"
          error={assign.error}
        />

        <div className="flex flex-wrap justify-end gap-4 md:px-12">
          <Button
            type="button"
            variant="outline"
            onClick={handleCancel}
            className="h-auto rounded-lg border-greyish-brown bg-off-white px-6 py-2 font-host text-sm leading-5 font-normal text-dark-greyish-brown hover:bg-off-white/80"
          >
            Cancel
          </Button>
          {status ? (
            <Button
              type="button"
              onClick={startAnother}
              className="h-auto rounded-lg bg-dark-green px-6 py-2 font-host text-sm leading-5 font-normal text-off-white hover:bg-dark-green/90"
            >
              Invite Another User
            </Button>
          ) : (
            <Button
              type="submit"
              loading={isPending || assign.isPending}
              className="h-auto rounded-lg bg-dark-green px-6 py-2 font-host text-sm leading-5 font-normal text-off-white hover:bg-dark-green/90"
            >
              Send Invitation
            </Button>
          )}
        </div>
      </form>
    </div>
  );
}

export default function CreateUser() {
  return (
    <div className="flex min-h-full flex-1 justify-center bg-off-white px-4 py-10 md:items-center">
      <InviteUserForm />
    </div>
  );
}
