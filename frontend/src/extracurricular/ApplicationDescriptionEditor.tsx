import { useState } from "react";
import { cn } from "cn";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { ErrorMessage } from "@/components/ui/error-message";
import {
  APPLICATION_WORD_LIMIT,
  edit,
  wordCount,
} from "./ExtracurricularShared";

interface ApplicationDescriptionEditorProps {
  // the description as last saved
  saved: string;
  saving: boolean;
  error: unknown;
  onSave: (description: string) => void;
}

// The student's editable "Application description" on the extracurricular
// page. Saves only when they press Save; Discard puts back the saved text.
export default function ApplicationDescriptionEditor({
  saved,
  saving,
  error,
  onSave,
}: ApplicationDescriptionEditorProps) {
  const [draft, setDraft] = useState(saved);
  const words = wordCount(draft);
  const overWordLimit = words > APPLICATION_WORD_LIMIT;
  // the save trims, so whitespace alone is not an unsaved change
  const dirty = draft.trim() !== saved.trim();

  return (
    <form
      className="flex flex-col gap-2"
      onSubmit={(event) => {
        event.preventDefault();
        if (dirty && !overWordLimit) onSave(draft);
      }}
    >
      <Label htmlFor="ec-view-app-description" className={edit.label}>
        Application description - up to {APPLICATION_WORD_LIMIT} words (Common
        App)
      </Label>
      <Textarea
        id="ec-view-app-description"
        className={cn(edit.input, "min-h-[176px]")}
        placeholder="Application Description"
        value={draft}
        onChange={(e) => setDraft(e.target.value)}
        disabled={saving}
        aria-invalid={overWordLimit || undefined}
        aria-describedby="ec-view-app-word-count"
      />
      <p
        id="ec-view-app-word-count"
        className={cn(
          "text-right text-xs text-[#303436]",
          overWordLimit && "text-destructive",
        )}
      >
        {words} / {APPLICATION_WORD_LIMIT} words
      </p>
      <ErrorMessage
        message={
          overWordLimit
            ? `Application description must be ${APPLICATION_WORD_LIMIT} words or fewer.`
            : undefined
        }
        error={error}
        prefix={overWordLimit ? undefined : "Couldn't save"}
      />
      <div className="flex justify-end gap-2">
        {dirty && (
          <Button
            type="button"
            variant="outline"
            className={edit.secondaryButton}
            disabled={saving}
            onClick={() => setDraft(saved)}
          >
            Discard
          </Button>
        )}
        <Button
          type="submit"
          className={edit.primaryButton}
          disabled={!dirty || overWordLimit || saving}
        >
          {saving ? "Saving..." : "Save"}
        </Button>
      </div>
    </form>
  );
}
