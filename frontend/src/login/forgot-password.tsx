import { useState, type SubmitEvent } from "react";
import { Link, useNavigate, type NavigateFunction } from "react-router-dom";
import type { UseMutationResult } from "@tanstack/react-query";
import {
  useForgotPassword,
  type ForgotPasswordMutationError,
  type ForgotPasswordMutationResult,
  type ForgotPasswordMutationVariables,
} from "../api/endpoints";
import { CLAIM_ACCOUNT_PATH, LOGIN_PATH } from "../contexts/auth-context";
import { ErrorMessage } from "@/components/ui/error-message";
import { TextField } from "@/profile/components/text-field";
import { AuthButton, AuthCard, AuthFooter } from "@/login/auth-card";

export default function ForgotPassword() {
  const [email, setEmail] = useState<string>("");
  const navigate: NavigateFunction = useNavigate();
  const {
    mutate,
    data,
    error,
    isPending,
  }: UseMutationResult<
    ForgotPasswordMutationResult,
    ForgotPasswordMutationError,
    ForgotPasswordMutationVariables
  > = useForgotPassword();

  const handleSubmit = (event: SubmitEvent<HTMLFormElement>): void => {
    event.preventDefault();
    mutate({ data: { email } });
  };

  if (data) {
    return (
      <AuthCard title="Check Your Email">
        <p className="font-host text-sm leading-5 text-light-black">
          {data.message} Use it to activate your account with a new password.
        </p>
        <div className="flex flex-col gap-[18px]">
          <AuthButton
            type="button"
            onClick={() => void navigate(CLAIM_ACCOUNT_PATH)}
          >
            Activate Account
          </AuthButton>
          <Link
            to={LOGIN_PATH}
            className="w-fit font-host text-xs leading-4 text-light-black underline"
          >
            Back to Login
          </Link>
        </div>
      </AuthCard>
    );
  }

  return (
    <AuthCard title="Forgot Password">
      <form onSubmit={handleSubmit} className="flex flex-col gap-[30px]">
        <div className="flex flex-col gap-2">
          <TextField
            label="Email"
            description="We'll email you a temporary password"
            type="email"
            autoComplete="email"
            placeholder="example@email.com"
            value={email}
            onChange={setEmail}
            required
          />
          <Link
            to={LOGIN_PATH}
            className="w-fit font-host text-xs leading-4 text-light-black underline"
          >
            Back to Login
          </Link>
        </div>
        <div className="flex flex-col gap-[18px]">
          <AuthButton type="submit" disabled={isPending}>
            {isPending ? "Sending..." : "Send Temporary Password"}
          </AuthButton>
          <ErrorMessage
            prefix="Couldn't send a temporary password"
            error={error}
          />
          <AuthFooter />
        </div>
      </form>
    </AuthCard>
  );
}
