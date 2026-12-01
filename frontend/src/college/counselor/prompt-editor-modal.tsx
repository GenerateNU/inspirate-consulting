import { useState } from "react";

import { errorMessage } from "../../api/client";
import { useCreateEssayPrompt, useUpdateEssayPrompt } from "../../api/endpoints";
import {
  EssayPromptLimitUnit as LimitUnit,
  type EssayPrompt,
} from "../../api/models";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import { Textarea } from "@/components/ui/textarea";
import { cycleOptions } from "../utils/shared";
import { toDateInput, toISODateTime } from "../utils/shared";

interface PromptEditorModalProps {
  collegeId: number;
  prompt?: EssayPrompt | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSaved: () => Promise<unknown> | void;
}

// Add/Edit Prompt modal from the hi-fi; prompt is null/undefined when adding
export default function PromptEditorModal({
  collegeId,
  prompt,
  open,
  onOpenChange,
  onSaved,
}: PromptEditorModalProps) {
  const isEditing = !!prompt;
  const [name, setName] = useState(prompt?.name ?? "");
  const [text, setText] = useState(prompt?.prompt ?? "");
  const [limitAmount, setLimitAmount] = useState(
    prompt ? String(prompt.limit_amount) : "",
  );
  const [limitUnit, setLimitUnit] = useState<string>(
    prompt?.limit_unit ?? LimitUnit.words,
  );
  const [dueDate, setDueDate] = useState(toDateInput(prompt?.due_date));
  const [appliesTo, setAppliesTo] = useState<string[]>(prompt?.applies_to ?? []);

  const create = useCreateEssayPrompt();
  const update = useUpdateEssayPrompt();
  const saving = create.isPending || update.isPending;
  const error = create.error ?? update.error;

  const toggleCycle = (cycle: string) => {
    setAppliesTo((current) =>
      current.includes(cycle)
        ? current.filter((c) => c !== cycle)
        : [...current, cycle],
    );
  };

  const submit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    // This dialog can be opened from the School Editor's own <form> (via a
    // portal, which still bubbles React's synthetic events through the
    // component tree) - without this, submitting here also submits that
    // outer form and silently re-saves its current draft state.
    event.stopPropagation();
    const body = {
      name: name.trim(),
      prompt: text.trim(),
      limit_amount: Number(limitAmount),
      limit_unit: limitUnit as EssayPrompt["limit_unit"],
      due_date: dueDate ? toISODateTime(dueDate) : undefined,
      applies_to: appliesTo as EssayPrompt["applies_to"],
    };

    const onSuccess = async () => {
      await onSaved();
      onOpenChange(false);
    };

    if (isEditing) {
      update.mutate(
        { id: prompt.id, data: body },
        { onSuccess: () => void onSuccess() },
      );
    } else {
      create.mutate(
        { id: collegeId, data: body },
        { onSuccess: () => void onSuccess() },
      );
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <form onSubmit={submit} className="flex flex-col gap-4">
          <DialogHeader>
            <DialogTitle>{isEditing ? "Edit Prompt" : "Add Prompt"}</DialogTitle>
          </DialogHeader>

          <div className="flex flex-col gap-2">
            <Label htmlFor="prompt-name">Essay Name</Label>
            <Input
              id="prompt-name"
              required
              placeholder="Name"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </div>

          <div className="flex flex-col gap-2">
            <Label htmlFor="prompt-text">Prompt</Label>
            <Textarea
              id="prompt-text"
              required
              placeholder="Prompt"
              value={text}
              onChange={(e) => setText(e.target.value)}
            />
          </div>

          <div className="flex flex-col gap-2">
            <Label>Limit</Label>
            <div className="flex gap-2">
              <Input
                type="number"
                min={1}
                required
                placeholder="Number"
                value={limitAmount}
                onChange={(e) => setLimitAmount(e.target.value)}
                className="flex-1"
              />
              <NativeSelect
                aria-label="Limit unit"
                value={limitUnit}
                onChange={(e) => setLimitUnit(e.target.value)}
                className="w-40"
              >
                <NativeSelectOption value={LimitUnit.words}>
                  Words
                </NativeSelectOption>
                <NativeSelectOption value={LimitUnit.characters}>
                  Characters
                </NativeSelectOption>
              </NativeSelect>
            </div>
          </div>

          <div className="flex flex-col gap-2">
            <Label htmlFor="prompt-due-date">Date Due</Label>
            <Input
              id="prompt-due-date"
              type="date"
              value={dueDate}
              onChange={(e) => setDueDate(e.target.value)}
            />
          </div>

          <fieldset className="flex flex-col gap-2">
            <legend className="mb-1 text-sm font-medium">Applies to</legend>
            <div className="flex flex-wrap gap-4">
              {cycleOptions.map((cycle) => (
                <label
                  key={cycle.value}
                  className="flex items-center gap-2 text-sm"
                >
                  <input
                    type="checkbox"
                    checked={appliesTo.includes(cycle.value)}
                    onChange={() => toggleCycle(cycle.value)}
                  />
                  {cycle.label}
                </label>
              ))}
            </div>
          </fieldset>

          {error && (
            <p role="alert" className="text-sm text-destructive">
              {errorMessage(error)}
            </p>
          )}

          <DialogFooter>
            <Button
              type="button"
              variant="ghost"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={saving}>
              {saving ? "Saving..." : isEditing ? "Save" : "Add Prompt"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
