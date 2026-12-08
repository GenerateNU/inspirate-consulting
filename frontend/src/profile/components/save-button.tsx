import { useLayoutEffect, useRef } from "react";
import { cn } from "@/lib/utils";
import {
  SaveProgressIcon,
  type SaveState,
} from "@/components/save-progress-icon";

export type { SaveState };

const SHRUNK_PX = 32;

// Submit button that shrinks into a spinning ring while saving, closes the
// ring on success, draws a check, then grows back into the button.
export function SaveButton({
  state,
  disabled,
  onSavedShown,
}: {
  state: SaveState;
  disabled: boolean;
  onSavedShown: () => void;
}) {
  const buttonRef = useRef<HTMLButtonElement>(null);
  const fullWidth = useRef(0);

  // Shrink to the ring when saving starts; grow back when returning to idle.
  useLayoutEffect(() => {
    const button = buttonRef.current;
    if (!button) return;
    if (state === "saving") {
      fullWidth.current = button.offsetWidth;
      button.style.width = `${fullWidth.current}px`;
      void button.offsetWidth;
      button.style.width = `${SHRUNK_PX}px`;
    } else if (state === "idle" && button.style.width) {
      button.style.width = `${fullWidth.current}px`;
      const clear = () => (button.style.width = "");
      button.addEventListener("transitionend", clear, { once: true });
      return () => button.removeEventListener("transitionend", clear);
    }
  }, [state]);

  const busy = state !== "idle";

  return (
    <button
      ref={buttonRef}
      type="submit"
      data-slot="save"
      disabled={disabled || busy}
      aria-label={busy ? "Saving changes" : undefined}
      className={cn(
        "relative flex h-8 items-center justify-center overflow-hidden rounded-lg bg-dark-green px-4 font-host text-xs leading-[normal] whitespace-nowrap text-off-white outline-none",
        "transition-[width,padding,border-radius,opacity,background-color] duration-300 ease-[cubic-bezier(0.4,0,0.2,1)] motion-reduce:transition-none",
        "hover:bg-dark-green/90 focus-visible:ring-[3px] focus-visible:ring-dark-green/30",
        busy
          ? "cursor-progress rounded-2xl px-0"
          : "disabled:cursor-not-allowed disabled:opacity-50",
      )}
    >
      <span
        className={cn("transition-opacity duration-150", busy && "opacity-0")}
      >
        Save Changes
      </span>
      <SaveProgressIcon
        state={state}
        onSavedShown={onSavedShown}
        className={cn(
          "absolute inset-0 m-auto size-[18px] overflow-visible opacity-0 transition-opacity duration-150",
          busy && "opacity-100",
        )}
      />
    </button>
  );
}
