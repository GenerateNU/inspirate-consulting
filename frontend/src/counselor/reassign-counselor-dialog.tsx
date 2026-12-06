import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";

import { getFetchStudentsQueryKey, useAssignCounselor } from "../api/endpoints";
import type { CounselorListItem, StudentListItem } from "../api/models";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { ErrorMessage } from "@/components/ui/error-message";
import { cn } from "@/lib/utils";

interface ReassignCounselorDialogProps {
  student: StudentListItem | null;
  counselors: CounselorListItem[];
  onClose: () => void;
}

// "Reassign" popup: pick the counselor a student should belong to
export default function ReassignCounselorDialog({
  student,
  counselors,
  onClose,
}: ReassignCounselorDialogProps) {
  const queryClient = useQueryClient();
  const assign = useAssignCounselor();
  
  const [selectedId, setSelectedId] = useState(student?.counselor_id ?? "");

  const save = () => {
    if (!student || !selectedId) return;
    assign.mutate(
      { data: { counselor_id: selectedId, user_id: student.user_id } },
      {
        onSuccess: async () => {
          await queryClient.invalidateQueries({
            queryKey: getFetchStudentsQueryKey(),
          });
          onClose();
        },
      },
    );
  };

  return (
    <Dialog open={student !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="gap-5 rounded-xl border-0 bg-white p-6 sm:max-w-[440px]">
        <DialogHeader className="gap-2 text-left">
          <DialogTitle className="font-jakarta text-xl font-semibold text-charcoal">
            Reassign {student?.name}
          </DialogTitle>
          <DialogDescription className="font-host text-sm text-dark-greyish-brown">
            Choose the counselor this student should be assigned to.
          </DialogDescription>
        </DialogHeader>

        <ul className="flex max-h-72 flex-col gap-2 overflow-y-auto">
          {counselors.map((counselor) => {
            const selected = counselor.id === selectedId;
            return (
              <li key={counselor.id}>
                <button
                  type="button"
                  aria-pressed={selected}
                  onClick={() => setSelectedId(counselor.id)}
                  className={cn(
                    "flex w-full items-center justify-between rounded-lg border px-4 py-2.5 text-left font-host text-sm text-charcoal",
                    selected
                      ? "border-dark-green bg-[#e6f5ef]"
                      : "border-cream bg-white hover:bg-off-white",
                  )}
                >
                  {counselor.name}
                  {counselor.id === student?.counselor_id && (
                    <span className="font-host text-xs text-dark-greyish-brown">
                      Current
                    </span>
                  )}
                </button>
              </li>
            );
          })}
        </ul>

        <ErrorMessage error={assign.error} prefix="Couldn't reassign" />

        <DialogFooter className="flex-row justify-end gap-2">
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg border border-greyish-brown bg-white px-4 py-2 font-host text-xs text-charcoal hover:bg-black/5"
          >
            Cancel
          </button>
          <button
            type="button"
            onClick={save}
            disabled={
              assign.isPending ||
              !selectedId ||
              selectedId === student?.counselor_id
            }
            className="rounded-lg bg-dark-green px-4 py-2 font-host text-xs text-white hover:bg-dark-green/90 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {assign.isPending ? "Saving..." : "Reassign"}
          </button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
