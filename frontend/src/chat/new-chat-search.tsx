import { useEffect, useId, useRef, useState, type KeyboardEvent } from "react";
import { useNavigate } from "react-router-dom";
import { keepPreviousData } from "@tanstack/react-query";

import { useListChatContacts } from "../api/endpoints";
import { ChatContactRole, type ChatContact } from "../api/models";
import { cn } from "../lib/utils";
import { Input } from "@/components/ui/input";
import { ErrorMessage } from "@/components/ui/error-message";
import { Skeleton } from "@/components/ui/skeleton";
import UserAvatar from "@/components/user-avatar";
import { useDebouncedSearch } from "../media/shared/hooks/use-debounced-search";

// most people shown at once
const MAX_RESULTS = 8;

interface NewChatSearchProps {
  // counselors can message anyone, so their results are labelled by role
  isCounselor: boolean;
}

// Search for someone to message. Opening the box shows suggestions before anything is typed.
export default function NewChatSearch({ isCounselor }: NewChatSearchProps) {
  const navigate = useNavigate();
  const listId = useId();
  const containerRef = useRef<HTMLDivElement>(null);
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);
  const debouncedQuery = useDebouncedSearch(query);

  const contactsQuery = useListChatContacts(
    { q: debouncedQuery || undefined, limit: MAX_RESULTS },
    { query: { enabled: open, placeholderData: keepPreviousData } },
  );
  const contacts = contactsQuery.data ?? [];
  // results can shrink after the highlighted row was picked
  const active = Math.min(activeIndex, contacts.length - 1);

  useEffect(() => {
    if (!open) return;
    const close = (event: MouseEvent) => {
      if (!containerRef.current?.contains(event.target as Node)) setOpen(false);
    };
    document.addEventListener("mousedown", close);
    return () => document.removeEventListener("mousedown", close);
  }, [open]);

  const pick = (contact: ChatContact) => {
    setOpen(false);
    setQuery("");
    void navigate(`/chats/${contact.user_id}`, {
      state: { name: contact.name },
    });
  };

  const handleKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Escape") {
      setOpen(false);
      return;
    }
    if (!open) {
      if (e.key === "ArrowDown") setOpen(true);
      return;
    }
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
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

  const typing = query.trim() !== "";
  const optionId = (i: number) => `${listId}-option-${i}`;

  return (
    <div ref={containerRef} className="relative mt-3">
      <Input
        role="combobox"
        aria-expanded={open}
        aria-controls={listId}
        aria-autocomplete="list"
        aria-activedescendant={
          open && contacts[active] ? optionId(active) : undefined
        }
        aria-label={isCounselor ? "Search people" : "Search counselors"}
        placeholder={
          isCounselor
            ? "Search people to start a chat"
            : "Search counselors to start a chat"
        }
        value={query}
        onFocus={() => setOpen(true)}
        onChange={(e) => {
          setQuery(e.target.value);
          setActiveIndex(0);
          setOpen(true);
        }}
        onKeyDown={handleKeyDown}
        className="bg-white"
      />

      {open && (
        <div className="absolute inset-x-0 top-full z-20 mt-1 overflow-hidden rounded-md border border-neutral-200 bg-white shadow-md">
          {!typing && (
            <p className="px-3 pt-2 pb-1 text-xs font-medium text-neutral-400">
              Suggested
            </p>
          )}

          {contactsQuery.error != null ? (
            <div className="px-3 py-2">
              <ErrorMessage
                error={contactsQuery.error}
                prefix="Couldn't load people"
                size="xs"
              />
            </div>
          ) : contactsQuery.isLoading ? (
            <ul aria-label="Loading people" className="flex flex-col">
              {Array.from({ length: 3 }, (_, i) => (
                <li key={i} className="flex items-center gap-2 px-3 py-2">
                  <Skeleton className="size-6 rounded-full bg-neutral-200" />
                  <Skeleton className="h-3 w-1/2 bg-neutral-200" />
                </li>
              ))}
            </ul>
          ) : (
            <ul
              id={listId}
              role="listbox"
              className="flex max-h-72 flex-col overflow-y-auto"
            >
              {contacts.length === 0 ? (
                <li className="px-3 py-2 text-sm text-neutral-500">
                  {typing
                    ? "No one matches that name."
                    : "No one to message yet."}
                </li>
              ) : (
                contacts.map((contact, i) => (
                  <li
                    key={contact.user_id}
                    id={optionId(i)}
                    role="option"
                    aria-selected={i === active}
                    data-slot="contact-option"
                    onMouseEnter={() => setActiveIndex(i)}
                    onClick={() => pick(contact)}
                    className={cn(
                      "flex cursor-pointer items-center gap-2 px-3 py-2 text-sm",
                      i === active && "bg-neutral-100",
                    )}
                  >
                    <UserAvatar
                      name={contact.name}
                      userId={contact.user_id}
                      pfpKey={contact.pfp_key}
                      className="size-6"
                      fallbackClassName="bg-mist text-[10px] text-neutral-600"
                    />
                    <span className="min-w-0 flex-1 truncate">
                      {contact.name}
                    </span>
                    {isCounselor && (
                      <span className="shrink-0 text-xs text-neutral-400">
                        {contact.role === ChatContactRole.counselor
                          ? "Counselor"
                          : "Student"}
                      </span>
                    )}
                  </li>
                ))
              )}
            </ul>
          )}
        </div>
      )}
    </div>
  );
}
