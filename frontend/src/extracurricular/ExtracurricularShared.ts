import type {
  CreateExtracurricularRequest,
  CreateExtracurricularRequestStatus as Status,
  CreateExtracurricularRequestType as Category,
  Extracurricular,
  UpdateExtracurricularRequest,
} from "../api/models";
import type { ApiError } from "../api/client";

export type { Category, Status };

export const CATEGORY_LABELS: Record<Category, string> = {
  maintenance: "Maintenance",
  investment: "Investment",
};

export const STATUS_LABELS: Record<Status, string> = {
  doing: "Currently doing",
  have_done: "Completed",
};

export const isCategory = (value: string): value is Category =>
  Object.hasOwn(CATEGORY_LABELS, value);

export const isStatus = (value: string): value is Status =>
  Object.hasOwn(STATUS_LABELS, value);

export const categoryLabel = (value: string) =>
  isCategory(value) ? CATEGORY_LABELS[value] : value;

export const statusLabel = (value: string) =>
  isStatus(value) ? STATUS_LABELS[value] : value;

// The API returns full ISO datetimes; date inputs need yyyy-MM-dd.
export const toDateInput = (value?: string | null) =>
  value ? value.slice(0, 10) : "";

// Today as yyyy-MM-dd in the user's local timezone, for capping date inputs
// that can't be in the future (e.g. when an activity started or an
// achievement happened).
export const todayDateInput = () => {
  const now = new Date();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${now.getFullYear()}-${month}-${day}`;
};

export function dateRangeLabel(item: Extracurricular) {
  const start = item.start_date?.slice(0, 4);
  if (!start) return "";
  if (item.status === "doing" && !item.end_date) return `${start} – Present`;
  const end = item.end_date?.slice(0, 4);
  return end && end !== start ? `${start} – ${end}` : start;
}

export type ActivityFormValues = {
  name: string;
  leadership_role: string;
  organization: string;
  type: Category;
  status: Status;
  start_date: string;
  end_date: string;
  hours_per_week: string;
  weeks_per_year: string;
  goals: string;
  application_description: string;
  ready_for_application: boolean;
};

export const emptyActivityValues: ActivityFormValues = {
  name: "",
  leadership_role: "",
  organization: "",
  type: "investment",
  status: "doing",
  start_date: "",
  end_date: "",
  hours_per_week: "",
  weeks_per_year: "",
  goals: "",
  application_description: "",
  ready_for_application: false,
};

export function toActivityFormValues(
  item: Extracurricular,
): ActivityFormValues {
  return {
    name: item.name,
    leadership_role: item.leadership_role ?? "",
    organization: item.organization,
    type: isCategory(item.type) ? item.type : emptyActivityValues.type,
    status: isStatus(item.status) ? item.status : emptyActivityValues.status,
    start_date: toDateInput(item.start_date),
    end_date: toDateInput(item.end_date),
    hours_per_week: item.hours_per_week?.toString() ?? "",
    weeks_per_year: item.weeks_per_year?.toString() ?? "",
    goals: item.goals ?? "",
    application_description: item.application_description ?? "",
    ready_for_application: item.ready_for_application,
  };
}

const numberOrNull = (value: string) => (value === "" ? null : Number(value));

const numberOrUndefined = (value: string) =>
  value === "" ? undefined : Number(value);

// POST body: empty optional fields are left out.
export function toCreateRequestBody(
  values: ActivityFormValues,
): CreateExtracurricularRequest {
  return {
    ...values,
    leadership_role: values.leadership_role || undefined,
    end_date: values.end_date || undefined,
    hours_per_week: numberOrUndefined(values.hours_per_week),
    weeks_per_year: numberOrUndefined(values.weeks_per_year),
    goals: values.goals || undefined,
    application_description: values.application_description || undefined,
  };
}

// PATCH body: empty optional fields are sent as null so they get cleared.
export function toUpdateRequestBody(
  values: ActivityFormValues,
): UpdateExtracurricularRequest {
  return {
    ...values,
    leadership_role: values.leadership_role || null,
    end_date: values.end_date || null,
    hours_per_week: numberOrNull(values.hours_per_week),
    weeks_per_year: numberOrNull(values.weeks_per_year),
    goals: values.goals || null,
    application_description: values.application_description || null,
  };
}

export const APPLICATION_WORD_LIMIT = 250;

export const wordCount = (text: string) =>
  text.trim() === "" ? 0 : text.trim().split(/\s+/).length;

const ordinal = (day: number) => {
  if (day % 100 >= 11 && day % 100 <= 13) return `${day}th`;
  return `${day}${["th", "st", "nd", "rd"][day % 10] ?? "th"}`;
};

// "November 3rd, 2026". Calendar dates (yyyy-MM-dd...) are read as-is so a
// timezone offset can't shift them a day; full timestamps use local time.
export function longDateLabel(value: string, { calendarDate = false } = {}) {
  const date = calendarDate
    ? new Date(`${value.slice(0, 10)}T00:00:00`)
    : new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  const month = date.toLocaleString("en-US", { month: "long" });
  return `${month} ${ordinal(date.getDate())}, ${date.getFullYear()}`;
}

// Tailwind class strings for the edit page (Figma: Extracurricular - Edit Activity).
export const edit = {
  card: "flex flex-col gap-6 rounded-xl border border-cream bg-white p-6",
  pageTitle: "font-jakarta text-[30px] font-bold text-charcoal",
  cardTitle: "font-jakarta text-xl font-medium text-charcoal",
  label: "text-sm leading-5 font-normal text-charcoal",
  input:
    "h-auto rounded-lg border-[#bdb7ad] bg-white px-4 py-3 text-sm leading-5 text-charcoal shadow-none placeholder:text-[#5e5c56] md:text-sm resize-none [appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none",
  // Native date inputs show their mm/dd/yyyy mask as text, not a placeholder.
  emptyDate: "text-[#5e5c56]",
  primaryButton:
    "h-auto rounded-lg bg-[#19664c] px-6 py-2 text-sm leading-5 font-normal text-[#fbfaf7] hover:bg-[#19664c]/90",
  dangerButton:
    "h-auto rounded-lg bg-[#b0132b] px-6 py-2 text-sm leading-5 font-normal text-[#fbfaf7] hover:bg-[#b0132b]/90",
  secondaryButton:
    "h-auto rounded-lg border-[#bdb7ad] bg-[#fbfaf7] px-6 py-2 text-sm leading-5 font-normal text-[#5e5c56] shadow-none",
  iconButton:
    "size-7 rounded-md text-charcoal [&_svg:not([class*='size-'])]:size-5",
  tag: "rounded-full bg-cream px-2 py-1 text-xs leading-none font-medium whitespace-nowrap text-[#5e5c56]",
};

// API field names -> the labels shown on the Add/Edit Extracurricular form.
const API_FIELD_LABELS: Record<string, string> = {
  name: "Activity / Sport Name",
  leadership_role: "Position",
  organization: "Organization",
  hours_per_week: "Hours Per Week",
  type: "Category",
  weeks_per_year: "Weeks Per Year",
  status: "Status",
  start_date: "Start Date",
  end_date: "End Date",
  goals: "Goals",
  application_description: "Application Description",
  ready_for_application: "Ready For College Application",
  description: "Description",
};

const fieldLabel = (apiName: string) =>
  API_FIELD_LABELS[apiName] ?? apiName.replaceAll("_", " ");

// Turns one of the API's validation messages (worded by Huma, e.g.
// "expected length >= 1" at "body.name") into a sentence about the form field.
function describeFieldError(location = "", message = ""): string {
  // A missing field is reported on its parent ("body") with the name inside the message.
  const missing = /^expected required property (\w+) to be present$/.exec(
    message,
  );
  if (missing) return `${fieldLabel(missing[1])} is required.`;

  const label = fieldLabel(location.replace(/^body\.?/, "") || "A field");
  let match: RegExpExecArray | null;
  if ((match = /^expected length >= (\d+)$/.exec(message)))
    return match[1] === "1"
      ? `${label} is required.`
      : `${label} must be at least ${match[1]} characters.`;
  if ((match = /^expected length <= (\d+)$/.exec(message)))
    return `${label} must be ${match[1]} characters or fewer.`;
  if ((match = /^expected number >= (-?[\d.]+)$/.exec(message)))
    return match[1] === "0"
      ? `${label} can't be negative.`
      : `${label} must be at least ${match[1]}.`;
  if ((match = /^expected number <= (-?[\d.]+)$/.exec(message)))
    return `${label} must be ${match[1]} or less.`;
  if (message === "expected integer") return `${label} must be a whole number.`;
  if (message === "expected number") return `${label} must be a number.`;
  if (message.startsWith("expected string to be RFC 3339 date"))
    return `${label} must be a valid date.`;
  if (message.startsWith("expected value to be one of"))
    return `Please choose a ${label} from the list.`;
  return `${label} isn't valid. Please check it and try again.`;
}

// The message shown when saving an activity fails, in place of the app-wide
// errorMessage() text ("validation failed", "unexpected error occurred", ...).
export function saveErrorMessage(error: unknown): string {
  const { info, status } = (error ?? {}) as ApiError;

  const fieldErrors = info?.errors ?? [];
  if (fieldErrors.length > 0) {
    // De-duplicate in case the API reports the same field twice.
    return [
      ...new Set(
        fieldErrors.map(({ location, message }) =>
          describeFieldError(location, message),
        ),
      ),
    ].join(" ");
  }

  switch (status) {
    case undefined:
      // No HTTP status means the request never got a response.
      return "We couldn't reach the server. Check your internet connection and try again.";
    case 400:
    case 422:
      return "Some of the details couldn't be saved. Please check the form and try again.";
    case 401:
      return "Your session has expired. Please sign in again, then save your activity.";
    case 403:
      return "You don't have permission to save this activity.";
    case 404:
      return "This activity couldn't be found. It may have been deleted.";
    case 429:
      return "Too many attempts in a short time. Please wait a moment and try again.";
  }
  if (status >= 500) {
    return "Something went wrong on our end while saving your activity. Please try again in a moment.";
  }
  return "Your activity couldn't be saved. Please try again.";
}
