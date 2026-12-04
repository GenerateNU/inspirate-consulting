import { useId, type ReactNode } from "react";
import { ErrorMessage } from "@/components/ui/error-message";

export const fieldClass =
  "w-full rounded-lg border border-greyish-brown bg-white px-4 py-3 font-host text-sm leading-5 text-dark-greyish-brown outline-none transition-[border-color,box-shadow] focus-visible:border-dark-green focus-visible:ring-[3px] focus-visible:ring-dark-green/20 disabled:cursor-not-allowed disabled:opacity-60 aria-invalid:border-danger";

interface FormFieldProps {
  label: string;
  description?: string;
  error?: string;
  children: (id: string) => ReactNode;
}

export function FormField({
  label,
  description,
  error,
  children,
}: FormFieldProps) {
  const id = useId();
  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-col gap-0.5">
        <label
          htmlFor={id}
          className="font-host text-sm leading-5 text-charcoal"
        >
          {label}
        </label>
        {description && (
          <p className="font-host text-xs text-light-black">{description}</p>
        )}
      </div>
      {children(id)}
      <ErrorMessage message={error} size="xs" />
    </div>
  );
}
