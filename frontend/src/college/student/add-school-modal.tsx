import { useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import { X } from "lucide-react";

import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";

import {
  CreatePersonalCollegeApplicationRequestBodyApplicationType as ApplicationType,
  CreatePersonalCollegeApplicationRequestBodyCategory as Category,
  UpdatePersonalCollegeApplicationRequestBodyInterest as Interest,
  type GlobalCollege,
} from "../../api/models";
import chatCircleIcon from "@/assets/college/chat-circle.svg";
import closeIcon from "@/assets/college/close-x.svg";
import plusIcon from "@/assets/college/plus.svg";
import trashIcon from "@/assets/college/trash.svg";
import searchIcon from "@/assets/college/search.svg";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@/components/ui/dialog";
import { cn } from "@/lib/utils";
import ChoiceChips from "../utils/components/choice-chips";
import { cycleLabel } from "../utils/shared";
import { useCollegeSearch } from "../utils/use-college-search";
import { categoryOptions, interestOptions } from "./application-labels";
import type { NewSchool } from "./use-my-college-list";
import { ErrorMessage } from "@/components/ui/error-message";
import { RowListSkeleton } from "@/components/loading-skeletons";
import { Spinner } from "@/components/ui/spinner";
import {
  SaveProgressIcon,
  type SaveState,
} from "@/components/save-progress-icon";
import { useMyCounselorChat } from "../../chat/use-my-counselor-chat";

// what the student has picked on one search result
interface Selection {
  cycle: ApplicationType | null;
  category: Category | null;
  interest: Interest | null;
}

const emptySelection: Selection = {
  cycle: null,
  category: null,
  interest: null,
};

// a school can be added once it has a cycle and a classification; interest is optional
const isComplete = (selection: Selection) =>
  selection.cycle != null && selection.category != null;

interface AddSchoolModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  addedCollegeIds: Set<number>;
  // adds one school to the list; rejects if it fails
  onAdd: (school: NewSchool) => Promise<void>;
  // asks to remove a school that's already on the list (the page confirms first)
  onRemove: (collegeId: number) => void;
}

// search for schools, pick the cycle -> classification -> interest for each,
// then + adds that school to My List right away
export default function AddSchoolModal({
  open,
  onOpenChange,
  addedCollegeIds,
  onAdd,
  onRemove,
}: AddSchoolModalProps) {
  const search = useCollegeSearch();
  const navigate = useNavigate();
  const counselorChat = useMyCounselorChat({ enabled: open });
  const [selections, setSelections] = useState<Record<number, Selection>>({});
  // the school whose unpicked required choices are shaking after + was clicked too early
  const [shakingId, setShakingId] = useState<number | null>(null);
  // each school being added runs the + button's spinner -> check animation
  const [saveStates, setSaveStates] = useState<Record<number, SaveState>>({});
  const [addError, setAddError] = useState<{
    collegeId: number;
    name: string;
    error: unknown;
  } | null>(null);
  const searchRef = useRef<HTMLInputElement>(null);

  const selectionFor = (id: number) => selections[id] ?? emptySelection;
  const select = (id: number, change: Partial<Selection>) => {
    // picking a choice mid-shake cuts the animation short before it can clear itself
    setShakingId(null);
    setSelections((prev) => {
      const next = { ...(prev[id] ?? emptySelection), ...change };
      // un-picking an earlier step clears the steps after it, which also unmarks the school
      if (next.cycle == null) next.category = null;
      if (next.category == null) next.interest = null;
      return { ...prev, [id]: next };
    });
  };

  const setSaveState = (id: number, state: SaveState) =>
    setSaveStates((prev) => {
      const next = { ...prev };
      if (state === "idle") delete next[id];
      else next[id] = state;
      return next;
    });

  const close = (nextOpen: boolean) => {
    if (!nextOpen) {
      setSelections({});
      setAddError(null);
    }
    onOpenChange(nextOpen);
  };

  const add = async (college: GlobalCollege) => {
    const selection = selectionFor(college.id);
    if (!isComplete(selection)) return;
    setAddError(null);
    setSaveState(college.id, "saving");
    try {
      await onAdd({
        globalCollegeId: college.id,
        applicationType: selection.cycle!,
        category: selection.category!,
        interest: selection.interest,
      });
      // the check finishes drawing before the row switches to its added state
      setSaveState(college.id, "saved");
    } catch (error) {
      setSaveState(college.id, "idle");
      setAddError({ collegeId: college.id, name: college.school_name, error });
    }
  };

  // once the check has shown, the row turns into its added state
  const finishAdding = (id: number) => {
    setSaveState(id, "idle");
    setSelections((prev) => {
      const next = { ...prev };
      delete next[id];
      return next;
    });
  };

  const renderResult = (college: GlobalCollege) => {
    const selection = selectionFor(college.id);
    const { cycle, category, interest } = selection;
    const offered = college.cycles ?? [];
    const saveState = saveStates[college.id] ?? "idle";
    const busy = saveState !== "idle";
    // stays on the + button until its check animation is done
    const added = addedCollegeIds.has(college.id) && !busy;
    const complete = isComplete(selection);
    const shaking = shakingId === college.id;
    const shakeClassName = "motion-safe:animate-shake";
    const stopShaking = () => setShakingId(null);

    return (
      <li key={college.id} className="flex flex-col gap-2.5">
        <div className="flex items-center justify-between gap-4 px-5 py-2.5">
          <div className="flex min-w-0 flex-1 flex-col gap-3">
            <div className="flex flex-col gap-1">
              <p className="font-jakarta text-xl leading-[normal] font-medium text-charcoal">
                {college.school_name}
              </p>
              <p className="font-host text-xs leading-[normal] text-charcoal/50">
                {college.school_location}
              </p>
            </div>

            {added ? null : offered.length === 0 ? (
              <p className="font-host text-xs text-warm-grey-dark">
                No application cycles yet. Ask your counselor to add them.
              </p>
            ) : (
              <>
                <div
                  className={cn(shaking && cycle == null && shakeClassName)}
                  onAnimationEnd={stopShaking}
                >
                  <ChoiceChips
                    label={`Application cycle for ${college.school_name}`}
                    options={offered.map(({ cycle: value }) => ({
                      value: value as ApplicationType,
                      label: cycleLabel(value),
                    }))}
                    value={cycle}
                    allowDeselect
                    disabled={busy}
                    onChange={(value) => select(college.id, { cycle: value })}
                  />
                </div>
                {cycle && (
                  <div
                    className={cn(
                      shaking && category == null && shakeClassName,
                    )}
                    onAnimationEnd={stopShaking}
                  >
                    <ChoiceChips
                      label={`Classification for ${college.school_name}`}
                      options={categoryOptions}
                      value={category}
                      allowDeselect
                      disabled={busy}
                      onChange={(value) =>
                        select(college.id, { category: value })
                      }
                      chipClassName="min-w-[60px]"
                    />
                  </div>
                )}
                {category && (
                  <ChoiceChips
                    label={`Interest in ${college.school_name}`}
                    options={interestOptions}
                    value={interest}
                    allowDeselect
                    disabled={busy}
                    onChange={(value) =>
                      select(college.id, { interest: value })
                    }
                  />
                )}
              </>
            )}
          </div>

          {added ? (
            <Tooltip>
              <TooltipTrigger asChild>
                <button
                  type="button"
                  data-slot="icon-button"
                  aria-label={`Remove ${college.school_name} from your list`}
                  onClick={() => onRemove(college.id)}
                  className="flex size-8 shrink-0 items-center justify-center rounded-full hover:bg-off-white"
                >
                  <img src={trashIcon} alt="" width={16} height={16} />
                </button>
              </TooltipTrigger>
              <TooltipContent>Remove from your list</TooltipContent>
            </Tooltip>
          ) : (
            <Tooltip>
              <TooltipTrigger asChild>
                {/* disabled buttons don't fire hover events in most browsers,
                  so the span (not the button) is the actual tooltip trigger;
                  pointer-events-none while adding lets hover pass through to it */}
                <span className="inline-flex shrink-0">
                  <button
                    type="button"
                    data-slot="icon-button"
                    // still clickable while incomplete, so a click can point at what's missing
                    aria-disabled={!complete}
                    aria-label={
                      busy
                        ? `Adding ${college.school_name} to your list`
                        : `Add ${college.school_name} to your list`
                    }
                    disabled={busy}
                    onClick={() => {
                      if (complete) void add(college);
                      else setShakingId(college.id);
                    }}
                    className={cn(
                      "flex size-8 shrink-0 items-center justify-center rounded-full border transition-colors duration-150",
                      busy
                        ? "pointer-events-none border-dark-green bg-dark-green text-off-white"
                        : "border-greyish-brown bg-off-white hover:bg-lightest-green aria-disabled:opacity-40 aria-disabled:hover:bg-off-white",
                    )}
                  >
                    {busy ? (
                      <SaveProgressIcon
                        state={saveState}
                        onSavedShown={() => finishAdding(college.id)}
                        className="size-[18px] overflow-visible"
                      />
                    ) : (
                      <img src={plusIcon} alt="" width={16} height={16} />
                    )}
                  </button>
                </span>
              </TooltipTrigger>
              <TooltipContent>
                {busy
                  ? "Adding to your list"
                  : complete
                    ? "Add to your list"
                    : "Selection Required"}
              </TooltipContent>
            </Tooltip>
          )}
        </div>
        <div aria-hidden="true" className="h-[2px] w-full bg-off-white" />
      </li>
    );
  };

  let results;
  if (search.isLoading || (search.searching && search.searchLoading)) {
    results = (
      <RowListSkeleton
        label="Loading schools"
        count={4}
        rowClassName="h-14 rounded-md"
        className="gap-2.5 px-5 py-2"
      />
    );
  } else if (search.error || (search.searching && search.searchError)) {
    results = (
      <ErrorMessage
        variant="banner"
        title="Couldn't load schools"
        error={search.error ?? search.searchError}
        onRetry={search.refetch}
        className="mx-5 w-auto"
      />
    );
  } else if (search.colleges.length === 0) {
    results = (
      <p className="py-6 text-center font-host text-sm text-warm-grey-dark">
        {search.searching ? "No matching schools." : "No schools yet."}
      </p>
    );
  } else {
    results = (
      <ul
        className={cn(
          "flex flex-col gap-2.5 transition-opacity",
          search.pending && "opacity-60",
        )}
      >
        {search.colleges.map(renderResult)}
      </ul>
    );
  }

  return (
    <Dialog open={open} onOpenChange={close}>
      <DialogContent
        showCloseButton={false}
        // start in the search box instead of on the close button
        onOpenAutoFocus={(e) => {
          e.preventDefault();
          searchRef.current?.focus();
        }}
        className="flex w-[712px] flex-col items-center gap-2 rounded-lg border-0 bg-off-white px-6 pt-5 pb-[25px] drop-shadow-[0px_1px_1.5px_rgba(22,25,29,0.1)] sm:max-w-[712px]"
      >
        <div className="flex w-full justify-end">
          <DialogClose asChild>
            <button
              type="button"
              data-slot="icon-button"
              aria-label="Close"
              className="rounded-sm hover:opacity-70"
            >
              <img src={closeIcon} alt="" width={20} height={20} />
            </button>
          </DialogClose>
        </div>
        <DialogTitle className="font-jakarta text-xl leading-[normal] font-medium text-black">
          Add School
        </DialogTitle>
        <DialogDescription className="sr-only">
          Search for schools, pick how you&apos;re applying to each, then use
          the plus button to add it to your list.
        </DialogDescription>

        <div className="flex h-[500px] max-h-[55vh] w-full flex-col gap-2.5 px-[30px] py-2.5">
          <label className="flex h-10 w-full shrink-0 items-center gap-2 rounded-full border border-greyish-brown bg-white px-3">
            <span className="flex size-4 shrink-0 items-center justify-center">
              {search.pending ? (
                <Spinner
                  label="Searching"
                  className="size-3.5 text-warm-grey"
                />
              ) : (
                <img src={searchIcon} alt="" width={12.6667} height={12.6667} />
              )}
            </span>
            <input
              type="text"
              ref={searchRef}
              data-slot="search-input"
              value={search.query}
              onChange={(e) => search.setQuery(e.target.value)}
              placeholder="Search by name or location"
              aria-label="Search schools"
              aria-busy={search.pending}
              className="min-w-0 flex-1 bg-transparent font-host text-sm text-charcoal outline-none placeholder:text-warm-grey"
            />
            {search.query !== "" && (
              <button
                type="button"
                data-slot="icon-button"
                aria-label="Clear search"
                onClick={() => {
                  search.setQuery("");
                  searchRef.current?.focus();
                }}
                className="flex size-6 shrink-0 items-center justify-center rounded-full text-warm-grey hover:bg-off-white hover:text-charcoal"
              >
                <X aria-hidden="true" className="size-3.5" />
              </button>
            )}
          </label>

          {addError && (
            <ErrorMessage
              error={addError.error}
              prefix={
                // the school was created but setting its interest failed
                addedCollegeIds.has(addError.collegeId)
                  ? `Added ${addError.name}, but couldn't save its interest`
                  : `Couldn't add ${addError.name}`
              }
            />
          )}

          <div className="min-h-0 flex-1 overflow-y-auto rounded-lg bg-white py-5 shadow-card">
            {results}
          </div>
        </div>

        <div className="flex flex-col items-center gap-[3px]">
          <p className="font-host text-xs leading-[normal] text-warm-grey-dark">
            Can&apos;t find your school?
          </p>
          <button
            type="button"
            data-slot="chat-counselor"
            disabled={counselorChat.isLoading}
            onClick={() => navigate(counselorChat.path)}
            className="flex h-[29px] items-center justify-center gap-[3px] rounded-[10px] border border-white bg-light-black px-4 py-2 font-host text-[13px] leading-[normal] text-white hover:bg-light-black/85 disabled:cursor-wait disabled:opacity-70"
          >
            {counselorChat.isLoading ? (
              <Spinner className="size-[15px]" />
            ) : (
              <img src={chatCircleIcon} alt="" width={15} height={15} />
            )}
            Chat with your counselor
          </button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
