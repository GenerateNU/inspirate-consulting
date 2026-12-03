import { Link } from "react-router-dom";
import {
  ArrowLeft,
  ChevronRight,
  Goal,
  Palette,
  Paperclip,
  StickyNote,
  Trophy,
} from "lucide-react";
import { cn } from "cn";
import { Skeleton } from "@/components/ui/skeleton";
import { InlineSkeleton, skeletonTint } from "@/components/loading-skeletons";
import { activityPageClass } from "./ActivityForm";
import { CategoryIcon, SectionCard } from "./sections";
import { edit } from "./ExtracurricularShared";

const bar = (className: string) => cn(skeletonTint, className);

interface ActivitySkeletonProps {
  backTo: string;
  backLabel: string;
}

// breadcrumb and title row shared by the view and edit placeholders
function ActivityHeaderSkeleton({ backTo, backLabel }: ActivitySkeletonProps) {
  return (
    <>
      <nav
        aria-label="Breadcrumb"
        className="flex items-center gap-2 text-xs text-[#303436]"
      >
        <Link to={backTo} className="flex items-center gap-2 hover:underline">
          <ArrowLeft className="size-4" aria-hidden="true" />
          {backLabel}
        </Link>
        <ChevronRight className="size-4" aria-hidden="true" />
        <InlineSkeleton className="h-4 w-24" />
      </nav>
      <div className="flex min-w-0 items-center gap-6">
        <CategoryIcon icon={Palette} />
        <h1 className={edit.pageTitle}>
          <InlineSkeleton className="h-9 w-72 max-w-full" />
        </h1>
      </div>
    </>
  );
}

// ActivityView-shaped placeholder: real section titles, data swapped for bars
export function ActivityViewSkeleton(props: ActivitySkeletonProps) {
  return (
    <div className={activityPageClass}>
      <ActivityHeaderSkeleton {...props} />
      <div
        role="status"
        aria-label="Loading extracurricular"
        className="flex flex-col gap-4"
      >
        <h2 className={edit.cardTitle}>Details</h2>
        <div className="grid gap-4 sm:grid-cols-2 md:grid-cols-3">
          {Array.from({ length: 9 }, (_, i) => (
            <div
              key={i}
              className="flex items-center gap-3 rounded-lg border border-cream bg-white p-4"
            >
              <Skeleton className={bar("size-8 shrink-0 rounded")} />
              <div className="flex flex-1 flex-col gap-2">
                <Skeleton className={bar("h-3 w-24")} />
                <Skeleton className={bar("h-4 w-32")} />
              </div>
            </div>
          ))}
        </div>

        <SectionCard icon={Trophy} title="Achievements & Awards">
          <div className="flex flex-wrap gap-4">
            <Skeleton className={bar("h-24 w-56 rounded-lg")} />
            <Skeleton className={bar("h-24 w-56 rounded-lg")} />
          </div>
        </SectionCard>

        <div className="grid gap-4 md:grid-cols-2">
          <SectionCard icon={StickyNote} title="Notes and Scratch Work">
            <div className="flex flex-col gap-3">
              <Skeleton className={bar("h-14 w-full rounded-lg")} />
              <Skeleton className={bar("h-14 w-full rounded-lg")} />
            </div>
          </SectionCard>
          <SectionCard icon={Goal} title="Goals">
            <Skeleton
              className={bar("min-h-[100px] w-full flex-1 rounded-lg")}
            />
          </SectionCard>
        </div>

        <SectionCard icon={Paperclip} title="Application Information">
          <Skeleton className={bar("h-[176px] w-full rounded-lg")} />
        </SectionCard>
      </div>
    </div>
  );
}

// ActivityForm-shaped placeholder for the edit page
export function ActivityFormSkeleton(props: ActivitySkeletonProps) {
  return (
    <div className={activityPageClass}>
      <div className="flex items-center justify-between gap-4">
        <div className="flex min-w-0 flex-1 flex-col gap-4">
          <ActivityHeaderSkeleton {...props} />
        </div>
        <Skeleton className={bar("h-10 w-24 self-end rounded-lg")} />
      </div>
      <div
        role="status"
        aria-label="Loading extracurricular"
        className="flex flex-col gap-2"
      >
        <h2 className={edit.cardTitle}>Details</h2>
        <div className="grid gap-x-4 gap-y-6 rounded-xl border border-cream bg-white p-6 md:grid-cols-3">
          {Array.from({ length: 9 }, (_, i) => (
            <div key={i} className="flex flex-col gap-2">
              <Skeleton className={bar("h-4 w-28")} />
              <Skeleton className={bar("h-10 w-full rounded-lg")} />
            </div>
          ))}
        </div>
      </div>
      <Skeleton className={bar("h-40 w-full rounded-xl")} />
      <Skeleton className={bar("h-40 w-full rounded-xl")} />
    </div>
  );
}
