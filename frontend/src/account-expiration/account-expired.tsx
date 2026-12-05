import { useState } from "react";
import { useAuthContext } from "../contexts/use-auth-context";
import { Button } from "@/components/ui/button";
import { ErrorMessage } from "@/components/ui/error-message";

const SUPPORT_EMAIL: string | undefined = import.meta.env.VITE_SUPPORT_EMAIL;

export default function AccountExpired() {
  const { logout } = useAuthContext();
  const [error, setError] = useState<unknown>(null);

  const handleLogout = async () => {
    setError(null);
    try {
      await logout();
    } catch (err) {
      setError(err);
    }
  };

  return (
    <div className="flex min-h-screen items-center justify-center bg-gray-50 px-4">
      <div className="w-full max-w-md rounded-lg bg-white p-8 text-center shadow-sm">
        <h1 className="text-2xl font-semibold text-gray-900">
          Your account is no longer active
        </h1>
        <p className="mt-4 text-gray-600">
          If you think this is a mistake, please contact{" "}
          {SUPPORT_EMAIL ? (
            <a
              href={`mailto:${SUPPORT_EMAIL}`}
              className="font-medium text-blue-700 underline hover:text-blue-800"
            >
              {SUPPORT_EMAIL}
            </a>
          ) : (
            "support"
          )}
          .
        </p>
        <Button onClick={handleLogout} className="mt-6">
          Log out
        </Button>
        <ErrorMessage
          error={error}
          prefix="Couldn't log out"
          className="mt-4"
        />
      </div>
    </div>
  );
}
