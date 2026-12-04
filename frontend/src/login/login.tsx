import { useState } from "react";
import { Link } from "react-router-dom";
import { useAuthContext } from "../contexts/use-auth-context";
import { FORGOT_PASSWORD_PATH } from "../contexts/auth-context";
import { ErrorMessage } from "@/components/ui/error-message";
import { TextField } from "@/profile/components/text-field";
import { AuthButton, AuthCard, AuthFooter } from "@/login/auth-card";

type Audience = "student" | "counselor";

interface LogInProps {
  audience?: Audience;
}

const emailLabel: Record<"default" | Audience, string> = {
  default: "Email",
  student: "Student Email",
  counselor: "Counselor Email",
};

export default function LogIn({ audience }: LogInProps) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<unknown>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const { login } = useAuthContext();

  const handleSubmit = async (event: React.SubmitEvent<HTMLElement>) => {
    event.preventDefault();
    setError(null);
    setIsSubmitting(true);
    try {
      await login(email, password);
    } catch (err) {
      setError(err);
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <AuthCard title="Login">
      <form onSubmit={handleSubmit} className="flex flex-col gap-[30px]">
        <div className="flex flex-col gap-[30px]">
          <TextField
            label={emailLabel[audience ?? "default"]}
            type="email"
            autoComplete="email"
            placeholder="example@email.com"
            value={email}
            onChange={setEmail}
            required
          />
          <div className="flex flex-col gap-2">
            <TextField
              label="Password"
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={setPassword}
              required
            />
            <Link
              to={FORGOT_PASSWORD_PATH}
              className="w-fit font-host text-xs leading-4 text-light-black underline"
            >
              Forgot Password?
            </Link>
          </div>
        </div>
        <div className="flex flex-col gap-[18px]">
          <AuthButton type="submit" disabled={isSubmitting}>
            {isSubmitting ? "Logging in..." : "Log In"}
          </AuthButton>
          <ErrorMessage prefix="Couldn't log in" error={error} />
          <AuthFooter />
        </div>
      </form>
    </AuthCard>
  );
}
