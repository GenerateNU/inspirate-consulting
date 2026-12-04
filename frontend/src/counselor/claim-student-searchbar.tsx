import { ChevronDown, Search } from "lucide-react";

import { Input } from "@/components/ui/input";
import { graduationYearOptions } from "@/lib/graduation-year";

/** A graduation year, or "" for every year. */
export type Grade = number | "";

interface ClaimStudentSearchbarProps {
  search: string;
  onSearchChange: (text: string) => void;
  grade: Grade;
  onGradeChange: (grade: Grade) => void;
}

export function ClaimStudentSearchbar({
  search,
  onSearchChange,
  grade,
  onGradeChange,
}: ClaimStudentSearchbarProps) {
  return (
    <div className="flex flex-wrap items-center gap-3 rounded-lg border border-cream bg-white p-4 shadow-card">
      <div className="relative min-w-[200px] flex-1">
        <Search
          aria-hidden="true"
          className="pointer-events-none absolute top-1/2 left-3 size-3.5 -translate-y-1/2 text-warm-grey"
          strokeWidth={2}
        />
        <Input
          type="search"
          value={search}
          onChange={(e) => onSearchChange(e.target.value)}
          placeholder="Filter by student name"
          aria-label="Filter by student name"
          className="h-8 rounded-full border-cream bg-white pr-3 pl-8 font-host text-xs text-charcoal shadow-none placeholder:text-warm-grey md:text-xs"
        />
      </div>
      <div className="relative w-[200px] shrink-0 max-md:w-full">
        <select
          aria-label="Filter by grade"
          value={grade}
          onChange={(e) =>
            onGradeChange(e.target.value === "" ? "" : Number(e.target.value))
          }
          className="h-8 w-full appearance-none rounded-full border border-cream bg-white pr-8 pl-3 font-host text-xs text-charcoal outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
        >
          <option value="">All Grades</option>
          {graduationYearOptions().map(({ value, label }) => (
            <option key={value} value={value}>
              {label}
            </option>
          ))}
        </select>
        <ChevronDown
          aria-hidden="true"
          className="pointer-events-none absolute top-1/2 right-3 size-3.5 -translate-y-1/2 text-warm-grey"
          strokeWidth={2}
        />
      </div>
    </div>
  );
}
