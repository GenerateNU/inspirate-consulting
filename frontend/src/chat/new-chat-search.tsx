import { useId, useState, type KeyboardEvent } from "react";
import { useNavigate } from "react-router-dom";
import { keepPreviousData } from "@tanstack/react-query";
import { Search, X } from "lucide-react";

import { useListChatContacts } from "../api/endpoints";
import { ChatContactRole, type ChatContact } from "../api/models";
import { cn } from "../lib/utils";
import { Input } from "@/components/ui/input";
import { ErrorMessage } from "@/components/ui/error-message";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/spinner";
import UserAvatar from "@/components/user-avatar";
import { useDebouncedSearch } from "../media/shared/hooks/use-debounced-search";

// most people shown at once
const MAX_RESULTS = 8;

interface NewChatSearchProps {
  // counselors can message anyone, so their results are labelled by role
  isCounselor: boolean;
  onClose: () => void;
}

// Picks someone to message. Suggestions show before anything is typed.
export default function NewChatSearch({
  isCounselor,
  onClose,
}: NewChatSearchProps) {
  const navigate = useNavigate();
  const listId = useId();
  const [query, setQuery] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);
  const debouncedQuery = useDebouncedSearch(query);

  const contactsQuery = useListChatContacts(
    { q: debouncedQuery || undefined, limit: MAX_RESULTS },
    { query: { placeholderData: keepPreviousData } },
  );
  const contacts = contactsQuery.data ?? [];
  // results can shrink after the highlighted row was picked
  const active = Math.min(activeIndex, contacts.length - 1);

  const typing = query.trim() !== "";

  const searching =
    query.trim() !== debouncedQuery ||
    (contactsQuery.isFetching && !contactsQuery.isLoading);
  const stale = searching && contacts.length > 0;

  const pick = (contact: ChatContact) => {
    onClose();
    void navigate(`/chats/${contact.user_id}`, {
      state: {
        name: contact.name,
        pfpKey: contact.pfp_key,
        pfpUrl: contact.pfp_url,
      },
    });
  };

  const handleKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Escape") {
      e.preventDefault();
      if (query) setQuery("");
      else onClose();
    } else if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      if (contacts.length === 0) return;
      const step = e.key === "ArrowDown" ? 1 : -1;
      setActiveIndex((active + step + contacts.length) % contacts.length);
    } else if (e.key === "Enter" && !e.nativeEvent.isComposing) {
      const contact = contacts[active];
      if (contact) {
        e.preventDefault();
        pick(contact);
      }
    }
  };

  const optionId = (i: number) => `${listId}-option-${i}`;

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="border-b border-neutral-200 px-5 py-3">
        <div className="relative">
          <Search
            aria-hidden
            className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-neutral-400"
          />
          <Input
            autoFocus
            role="combobox"
            aria-expanded
            aria-controls={listId}
            aria-autocomplete="list"
            aria-busy={searching || contactsQuery.isLoading}
            aria-activedescendant={
              contacts[active] ? optionId(active) : undefined
            }
            aria-label={isCounselor ? "Search people" : "Search counselors"}
            placeholder={isCounselor ? "Search by name" : "Search counselors"}
            value={query}
            onChange={(e) => {
              setQuery(e.target.value);
              setActiveIndex(0);
            }}
            onKeyDown={handleKeyDown}
            className="bg-white px-9"
          />
          <div className="absolute top-1/2 right-2 flex -translate-y-1/2 items-center">
            {searching ? (
              <Spinner
                label="Searching"
                className="mr-1 size-4 text-neutral-400"
              />
            ) : (
              typing && (
                <button
                  type="button"
                  aria-label="Clear search"
                  onClick={() => setQuery("")}
                  className="flex size-6 items-center justify-center rounded-full text-neutral-400 hover:bg-neutral-100 hover:text-neutral-600"
                >
                  <X className="size-3.5" />
                </button>
              )
            )}
          </div>
        </div>
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto">
        {!typing && contacts.length > 0 && (
          <p className="px-5 pt-4 pb-1 text-xs font-medium tracking-wide text-neutral-400 uppercase">
            Suggested
          </p>
        )}

        {contactsQuery.error != null ? (
          <div className="p-5">
            <ErrorMessage
              variant="banner"
              title="Couldn't load people"
              error={contactsQuery.error}
              onRetry={contactsQuery.refetch}
            />
          </div>
        ) : contactsQuery.isLoading ? (
          <ul aria-label="Loading people" className="flex flex-col pt-2">
            {Array.from({ length: 5 }, (_, i) => (
              <li key={i} className="flex items-center gap-3 px-5 py-2.5">
                <Skeleton className="size-9 rounded-full" />
                <Skeleton className="h-4 w-1/2" />
              </li>
            ))}
          </ul>
        ) : (
          <ul
            id={listId}
            role="listbox"
            aria-label={typing ? "Search results" : "Suggested people"}
            className={cn(
              "flex flex-col transition-opacity",
              stale && "opacity-60",
            )}
          >
            {contacts.map((contact, i) => (
              <li
                key={contact.user_id}
                id={optionId(i)}
                role="option"
                aria-selected={i === active}
                data-slot="contact-option"
                onMouseEnter={() => setActiveIndex(i)}
                onClick={() => pick(contact)}
                className={cn(
                  "flex cursor-pointer items-center gap-3 px-5 py-2.5",
                  i === active && "bg-neutral-100",
                )}
              >
                <UserAvatar
                  name={contact.name}
                  userId={contact.user_id}
                  pfpKey={contact.pfp_key}
                  src={contact.pfp_url}
                  className="size-9"
                  fallbackClassName="bg-mist text-xs text-neutral-600"
                />
                <span className="min-w-0 flex-1 truncate">{contact.name}</span>
                {isCounselor && (
                  <span className="shrink-0 text-xs text-neutral-400">
                    {contact.role === ChatContactRole.counselor
                      ? "Counselor"
                      : "Student"}
                  </span>
                )}
              </li>
            ))}
          </ul>
        )}

        {contactsQuery.isSuccess && contacts.length === 0 && (
          <p className="px-5 py-8 text-center text-sm text-neutral-500">
            {searching
              ? "Searching…"
              : typing
                ? `No one matches “${query.trim()}”.`
                : isCounselor
                  ? "There's no one to message yet."
                  : "You don't have a counselor to message yet."}
          </p>
        )}
      </div>
    </div>
  );
}
