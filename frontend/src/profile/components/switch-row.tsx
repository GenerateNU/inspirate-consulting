import { useId } from "react";
import { cn } from "@/lib/utils";
import { Switch } from "@/components/ui/switch";

interface SwitchRowProps {
  label: string;
  description: string;
  checked: boolean;
  onChange: (checked: boolean) => void;
  disabled?: boolean;
}

export function SwitchRow({
  label,
  description,
  checked,
  onChange,
  disabled,
}: SwitchRowProps) {
  const id = useId();
  const descriptionId = `${id}-desc`;
  return (
    <div
      className={cn(
        "flex items-center justify-between gap-4 sm:col-span-2",
        disabled && "opacity-60",
      )}
    >
      <div className="flex min-w-0 flex-col gap-0.5">
        <label
          htmlFor={id}
          className="font-host text-sm leading-5 text-charcoal"
        >
          {label}
        </label>
        <p
          id={descriptionId}
          className="font-host text-xs text-dark-greyish-brown"
        >
          {description}
        </p>
      </div>
      <Switch
        id={id}
        aria-describedby={descriptionId}
        checked={checked}
        onCheckedChange={onChange}
        disabled={disabled}
      />
    </div>
  );
}
