import { useState } from "react";
import { PersonStanding } from "lucide-react";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { InviteUserForm } from "@/user/create-user";

export function InviteUserCard() {
  const [inviteOpen, setInviteOpen] = useState(false);

  return (
    <section
      aria-label="Invite a user"
      className="flex w-full flex-wrap items-center justify-between gap-4 rounded-md border border-cream bg-white p-6 shadow-card"
    >
      <div className="flex items-center gap-4">
        <PersonStanding
          aria-hidden="true"
          className="size-11 shrink-0 text-charcoal"
          strokeWidth={1.5}
        />
        <div className="flex flex-col">
          <p className="font-host text-sm leading-5 text-charcoal">
            Don&apos;t see a student in the directory?
          </p>
          <p className="font-host text-xs leading-4 text-dark-greyish-brown">
            Invite a user to the Inspirate Consulting Hub!
          </p>
        </div>
      </div>
      <Popover open={inviteOpen} onOpenChange={setInviteOpen}>
        <PopoverTrigger
          data-slot="send-invite"
          className="flex h-9 items-center rounded-lg border border-greyish-brown bg-white px-4 font-host text-xs leading-[normal] whitespace-nowrap text-charcoal outline-none transition-colors hover:bg-black/5 focus-visible:ring-[3px] focus-visible:ring-dark-green/30"
        >
          Send Invite
        </PopoverTrigger>
        {/* the form is its own card, so the popover adds no frame of its own.
            Capped to the viewport and scrolls when the form is taller */}
        <PopoverContent
          align="end"
          collisionPadding={16}
          className="max-h-[min(calc(100vh-2rem),var(--radix-popover-content-available-height))] w-[min(1030px,calc(100vw-2rem))] overflow-y-auto rounded-lg border-0 bg-transparent p-0 shadow-none"
        >
          <InviteUserForm onClose={() => setInviteOpen(false)} />
        </PopoverContent>
      </Popover>
    </section>
  );
}
