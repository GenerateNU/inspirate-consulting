import type { ReactNode } from "react";
import { Link } from "react-router-dom";
import { Palette } from "lucide-react";

import arrowLeftIcon from "@/assets/college/arrow-left.svg";
import { cn } from "cn";
import { edit } from "../ExtracurricularShared";
import { CategoryIcon } from "./SectionCard";

interface ActivityHeaderProps {
  title: ReactNode;
  backTo: string;
  // where the back arrow goes, read out as "Back to <backLabel>"
  backLabel: string;
  showTitleIcon?: boolean;
  // shown right after the title, e.g. the Edit pencil
  titleAction?: ReactNode;
  // the page's buttons on the right, e.g. Save
  actions?: ReactNode;
}

// header row: back arrow, category icon, title, and the page's buttons
export function ActivityHeader({
  title,
  backTo,
  backLabel,
  showTitleIcon = true,
  titleAction,
  actions,
}: ActivityHeaderProps) {
  return (
    // From md up the back arrow sits in the page's left padding, so the title
    // lines up with the cards below; on narrow screens it stays in the row.
    // The link needs its fixed size: placed with right-full it has no room of
    // its own, so it would shrink to 0 and take the arrow image with it.
    <div className="relative flex w-full min-w-0 items-center gap-4">
      <Link
        to={backTo}
        aria-label={`Back to ${backLabel}`}
        className="size-8 shrink-0 rounded-md hover:bg-black/5 focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none md:absolute md:top-1/2 md:right-full md:mr-9 md:-translate-y-1/2"
      >
        <img
          src={arrowLeftIcon}
          alt=""
          width={32}
          height={32}
          className="block"
        />
      </Link>
      <div className="flex min-w-0 flex-1 items-center gap-4">
        <div className="flex min-w-0 items-center gap-6">
          {showTitleIcon && <CategoryIcon icon={Palette} />}
          <h1 className={cn(edit.pageTitle, "truncate")}>{title}</h1>
        </div>
        {titleAction}
      </div>
      {actions}
    </div>
  );
}
