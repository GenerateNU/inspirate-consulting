import type { FormEvent, KeyboardEvent, ReactNode } from "react";
import { SendHorizontal } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";

interface ChatComposerProps {
  value: string;
  onChange: (value: string) => void;
  onSend: () => void;
  canSend: boolean;
  sending?: boolean;
  placeholder: string;
  inputLabel: string;
  sendLabel: string;
  error?: ReactNode;
}

// Message input with the send button inside the bar.
export default function ChatComposer({
  value,
  onChange,
  onSend,
  canSend,
  sending = false,
  placeholder,
  inputLabel,
  sendLabel,
  error,
}: ChatComposerProps) {
  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    if (canSend) onSend();
  };

  const handleKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
      e.preventDefault();
      if (canSend) onSend();
    }
  };

  return (
    <form onSubmit={handleSubmit} className="px-6 pt-2 pb-6 md:px-10">
      <div className="flex items-end gap-2 rounded-xl border border-neutral-200 bg-white py-2 pr-2 pl-6 transition-[color,box-shadow] focus-within:border-ring focus-within:ring-[3px] focus-within:ring-ring/50">
        <Textarea
          rows={1}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder={placeholder}
          aria-label={inputLabel}
          className="max-h-40 min-h-0 flex-1 resize-none rounded-none border-0 bg-transparent px-0 py-3 text-base shadow-none focus-visible:ring-0 md:text-base dark:bg-transparent"
        />
        <Button
          type="submit"
          size="icon-lg"
          disabled={!canSend}
          aria-busy={sending || undefined}
          aria-label={sendLabel}
          className="mb-1 rounded-full bg-forest text-white hover:bg-forest/90 disabled:bg-neutral-200 disabled:text-neutral-400 disabled:opacity-100"
        >
          {sending ? (
            <Spinner label="Sending" className="size-5" />
          ) : (
            <SendHorizontal className="size-5" />
          )}
        </Button>
      </div>
      {error}
    </form>
  );
}
