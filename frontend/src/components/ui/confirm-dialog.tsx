import { useRef, type ReactNode } from "react";
import { AlertDialog } from "radix-ui";
import { XIcon } from "lucide-react";
import { cn } from "cn";
import { ErrorMessage } from "@/components/ui/error-message";
import { Spinner } from "@/components/ui/spinner";

type ConfirmDialogProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: ReactNode;
  description?: ReactNode;
  confirmLabel: string;
  cancelLabel?: string;
  // "destructive" (red) for deletes and other irreversible actions.
  variant?: "destructive" | "default";
  // Keeps the dialog open with the confirm button disabled while the
  // action runs. The caller closes it via `onOpenChange(false)` when done.
  pending?: boolean;
  // The action's failure, shown above the buttons so the user can retry or cancel.
  error?: unknown;
  // Lead-in for the error, e.g. "Couldn't delete".
  errorPrefix?: string;
  // Text shown instead of the error's own message, e.g. why it can't be deleted.
  errorMessage?: ReactNode;
  // Disables the confirm button, e.g. when the action is known to be blocked.
  confirmDisabled?: boolean;
  onConfirm: () => void;
};

/**
 * Confirmation popup (Figma: "Remove item confirmation"). Controlled: the
 * caller owns `open`. Focus starts on Cancel, the safe choice.
 *
 * @example
 * <ConfirmDialog
 *   open={confirming}
 *   onOpenChange={setConfirming}
 *   title="Are you sure you want to delete this note?"
 *   description="Once deleted, this cannot be recovered."
 *   confirmLabel="Delete Note"
 *   pending={isDeleting}
 *   onConfirm={handleDelete}
 * />
 */
function ConfirmDialog({
  open,
  onOpenChange,
  title,
  description,
  confirmLabel,
  cancelLabel = "Cancel",
  variant = "destructive",
  pending = false,
  error,
  errorPrefix,
  errorMessage,
  confirmDisabled = false,
  onConfirm,
}: ConfirmDialogProps) {
  const cancelRef = useRef<HTMLButtonElement>(null);

  return (
    <AlertDialog.Root open={open} onOpenChange={onOpenChange}>
      <AlertDialog.Portal>
        <AlertDialog.Overlay
          data-slot="confirm-dialog-overlay"
          className="fixed inset-0 z-50 bg-[rgba(44,44,44,0.36)] data-[state=open]:animate-in data-[state=open]:fade-in-0"
        />
        <AlertDialog.Content
          data-slot="confirm-dialog"
          className="fixed top-1/2 left-1/2 z-50 flex w-[calc(100%-2rem)] max-w-[420px] -translate-x-1/2 -translate-y-1/2 flex-col gap-6 rounded-xl bg-white p-6 font-host-grotesk shadow-[0px_8px_32px_0px_rgba(0,0,0,0.16)] data-[state=open]:animate-in data-[state=open]:fade-in-0 data-[state=open]:zoom-in-95"
          onOpenAutoFocus={(event) => {
            event.preventDefault();
            cancelRef.current?.focus();
          }}
        >
          <AlertDialog.Cancel asChild>
            <button
              type="button"
              data-slot="confirm-dialog-close"
              className="absolute top-4 right-4 rounded-md p-1 text-[#575c57] transition-colors outline-none hover:bg-black/5 hover:text-charcoal focus-visible:ring-[3px] focus-visible:ring-ring/50"
              aria-label="Close"
            >
              <XIcon className="size-4" aria-hidden="true" />
            </button>
          </AlertDialog.Cancel>
          <div className="flex flex-col gap-2 pr-6">
            <AlertDialog.Title className="font-jakarta text-lg leading-7 font-medium text-[#1c261f]">
              {title}
            </AlertDialog.Title>
            {description && (
              <AlertDialog.Description className="text-sm leading-5 text-[#575c57]">
                {description}
              </AlertDialog.Description>
            )}
          </div>
          <ErrorMessage
            error={error}
            message={errorMessage}
            prefix={errorMessage ? undefined : errorPrefix}
          />
          <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
            <AlertDialog.Cancel asChild>
              <button
                ref={cancelRef}
                type="button"
                data-slot="confirm-dialog-cancel"
                className="h-9 rounded-lg border border-[#d4d6d4] bg-white px-4 text-sm font-medium text-[#1c261f] transition-colors outline-none hover:bg-[#f4f5f4] focus-visible:ring-[3px] focus-visible:ring-ring/50"
              >
                {cancelLabel}
              </button>
            </AlertDialog.Cancel>
            {/* Not AlertDialog.Action: that closes immediately, and the
                dialog should stay up until the action finishes. */}
            <button
              type="button"
              data-slot="confirm-dialog-confirm"
              onClick={onConfirm}
              disabled={pending || confirmDisabled}
              aria-busy={pending || undefined}
              className={cn(
                "flex h-9 items-center justify-center gap-2 rounded-lg px-4 text-sm font-medium text-white transition-colors outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:opacity-50",
                variant === "destructive"
                  ? "bg-[#a6261f] hover:bg-[#a6261f]/90"
                  : "bg-[#19664c] hover:bg-[#19664c]/90",
              )}
            >
              {pending && <Spinner />}
              {confirmLabel}
            </button>
          </div>
        </AlertDialog.Content>
      </AlertDialog.Portal>
    </AlertDialog.Root>
  );
}

export { ConfirmDialog };
export type { ConfirmDialogProps };
