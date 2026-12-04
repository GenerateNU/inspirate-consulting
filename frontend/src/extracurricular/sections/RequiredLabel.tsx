import type { ComponentProps } from "react";
import { Label } from "@/components/ui/label";

// Label with a red asterisk. Put `required` on the input too so screen readers
// announce it; the asterisk itself is hidden from them.
export function RequiredLabel({
  children,
  ...props
}: ComponentProps<typeof Label>) {
  return (
    <Label {...props}>
      {children}
      <span aria-hidden="true" className="-ml-1.5 text-danger">
        *
      </span>
    </Label>
  );
}
