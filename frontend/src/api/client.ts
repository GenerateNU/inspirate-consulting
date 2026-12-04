import { QueryClient } from "@tanstack/react-query";

import type { ErrorDetail, ErrorModel } from "./models";

// The backend answers with one of two error bodies: huma's error model
// ({ title, detail, errors }) for auth and validation failures, and
// { code, message } from handlers (internal/errs). `message` is a string, or a
// field -> problem map for invalid request data.
type ErrorBody = ErrorModel & {
  code?: number;
  message?: string | Record<string, string>;
};

// Shape of the errors thrown by the generated client on non-2xx responses.
export type ApiError = Error & { info?: ErrorBody; status?: number };

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      // 4xx responses won't succeed on retry, so only retry network/5xx errors.
      retry: (failureCount, error: ApiError) =>
        !(error.status && error.status < 500) && failureCount < 3,
    },
  },
});

const sentence = (text: string) => {
  const trimmed = text.trim();
  const capitalized = trimmed.charAt(0).toUpperCase() + trimmed.slice(1);
  return /[.!?]$/.test(capitalized) ? capitalized : `${capitalized}.`;
};

// "body.hours_per_week" -> "Hours per week"
const fieldName = (location = "") => {
  const name = location
    .replace(/^(body|path|query|header)\.?/, "")
    .replace(/\[\d+\]/g, "")
    .split(".")
    .pop()
    ?.replaceAll("_", " ");
  return name ? name.charAt(0).toUpperCase() + name.slice(1) : "";
};

// Huma's validation wording ("expected length >= 1") as a sentence about the field.
function describeFieldError({ location, message = "" }: ErrorDetail) {
  const missing = /^expected required property (\w+) to be present$/.exec(
    message,
  );
  if (missing) return `${fieldName(missing[1])} is required.`;

  const field = fieldName(location) || "A field";
  let match: RegExpExecArray | null;
  if ((match = /^expected length >= (\d+)$/.exec(message)))
    return match[1] === "1"
      ? `${field} is required.`
      : `${field} must be at least ${match[1]} characters.`;
  if ((match = /^expected length <= (\d+)$/.exec(message)))
    return `${field} must be ${match[1]} characters or fewer.`;
  if ((match = /^expected number >= (-?[\d.]+)$/.exec(message)))
    return `${field} must be at least ${match[1]}.`;
  if ((match = /^expected number <= (-?[\d.]+)$/.exec(message)))
    return `${field} must be ${match[1]} or less.`;
  if (message === "expected integer") return `${field} must be a whole number.`;
  if (message === "expected number") return `${field} must be a number.`;
  if (message.startsWith("expected string to be RFC 3339 date"))
    return `${field} must be a valid date.`;
  if (message.startsWith("expected string to be RFC 5322 email"))
    return `${field} must be a valid email address.`;
  if (message.startsWith("expected value to be one of"))
    return `Please choose a valid ${field.toLowerCase()}.`;
  return message ? `${field}: ${sentence(message)}` : `${field} isn't valid.`;
}

// What to say when the server gave no usable explanation of its own.
function statusMessage(status: number) {
  switch (status) {
    case 400:
    case 422:
      return "Some of the information wasn't valid. Please check it and try again.";
    case 401:
      return "Your session has expired. Please sign in again.";
    case 403:
      return "You don't have permission to do that.";
    case 404:
      return "That item couldn't be found. It may have been deleted.";
    case 409:
      return "That conflicts with something that already exists.";
    case 413:
      return "That file is too large to upload.";
    case 429:
      return "Too many attempts in a short time. Please wait a moment and try again.";
  }
  if (status >= 500)
    return "Something went wrong on our end. Please try again in a moment.";
  return `The request failed (error ${status}). Please try again.`;
}

// The backend's own message, reworded where it's developer-facing.
function serverMessage(info: ErrorBody, status: number | undefined) {
  // server errors carry internals (e.g. "Failed to read base query: ..."), never show them
  if (status !== undefined && status >= 500) return null;

  const fieldErrors = (info.errors ?? []).filter((e) => e.message);
  if (fieldErrors.length > 0)
    return [...new Set(fieldErrors.map(describeFieldError))].join(" ");

  const { message } = info;
  if (message && typeof message === "object") {
    const problems = Object.entries(message).map(
      ([field, problem]) => `${fieldName(field)}: ${sentence(problem)}`,
    );
    if (problems.length > 0) return problems.join(" ");
  }

  const text = (typeof message === "string" && message) || info.detail || "";
  // huma's catch-alls say nothing the status doesn't
  if (
    !text ||
    /^(validation failed|unexpected error occurred|unauthorized|insufficient role)$/i.test(
      text,
    )
  )
    return null;

  let match: RegExpExecArray | null;
  // "global college with id='3' not found"
  if ((match = /^(.+?) with \w+='[^']*' not found$/.exec(text)))
    return `That ${match[1].replaceAll("_", " ")} couldn't be found. It may have been deleted.`;
  // "conflict: essay group with name='Drafts' already exists"
  if (
    (match = /^conflict: (.+?) with \w+='([^']*)' already exists$/.exec(text))
  ) {
    const thing = match[1].replaceAll("_", " ");
    return `${/^[aeiou]/i.test(thing) ? "An" : "A"} ${thing} named "${match[2]}" already exists.`;
  }
  return sentence(text);
}

/** A user-facing explanation of any error: API failures, network problems, or thrown errors. */
export const errorMessage = (error: unknown): string => {
  if (error == null) return "Something went wrong. Please try again.";
  if (typeof error === "string") return error;

  const { info, status, message, name } = error as ApiError;

  // fetch() itself failed: offline, DNS, CORS, or the server is down
  if (error instanceof TypeError && status === undefined)
    return "Couldn't reach the server. Check your internet connection and try again.";
  // a non-JSON reply, e.g. a proxy's HTML error page
  if (error instanceof SyntaxError || name === "SyntaxError")
    return "The server sent an unexpected response. Please try again in a moment.";
  if (name === "AbortError")
    return "The request was cancelled. Please try again.";

  if (status !== undefined) {
    return (info && serverMessage(info, status)) || statusMessage(status);
  }
  return message
    ? sentence(message)
    : "Something went wrong. Please try again.";
};

/** PUTs a file to a presigned storage URL, throwing a user-facing error when it fails. */
export async function putToStorage(uploadUrl: string, file: File) {
  let response: Response;
  try {
    response = await fetch(uploadUrl, {
      method: "PUT",
      body: file,
      headers: { "Content-Type": file.type },
    });
  } catch {
    throw new Error(
      "The file couldn't be uploaded. Check your internet connection and try again.",
    );
  }
  if (response.status === 403)
    throw new Error(
      "The upload link expired before the file finished uploading. Please try again.",
    );
  if (response.status === 413)
    throw new Error("That file is too large to upload.");
  if (!response.ok)
    throw new Error(
      `The file couldn't be uploaded (storage error ${response.status}). Please try again.`,
    );
}
