import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { keepPreviousData } from "@tanstack/react-query";

import { useFetchStudents } from "../api/endpoints";
import { Input } from "@/components/ui/input";
import { ErrorMessage } from "@/components/ui/error-message";
import UserAvatar from "@/components/user-avatar";
import { useDebouncedSearch } from "../media/shared/hooks/use-debounced-search";

// most matches shown 
const MAX_MATCHES = 6;

// counselor's "start a chat": search their own students by name and pick one
export default function NewStudentChat() {
  const navigate = useNavigate();
  const [query, setQuery] = useState("");
  const debouncedQuery = useDebouncedSearch(query);
  const searching = debouncedQuery !== "";

  const studentsQuery = useFetchStudents(
    { name: debouncedQuery, only_mine: true, limit: MAX_MATCHES },
    { query: { enabled: searching, placeholderData: keepPreviousData } },
  );
  const matches = studentsQuery.data?.students ?? [];

  return (
    <div className="mt-3 flex flex-col gap-1">
      <Input
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        placeholder="Search your students to start a chat"
        aria-label="Search your students"
        className="bg-white"
      />

      <ErrorMessage
        error={studentsQuery.error}
        prefix="Couldn't search your students"
        size="xs"
      />

      {query.trim() !== "" && searching && !studentsQuery.isLoading && (
        <ul className="mt-1 flex flex-col rounded-md border border-neutral-200 bg-white">
          {matches.length === 0 ? (
            <li className="px-3 py-2 text-sm text-neutral-500">
              No matching students.
            </li>
          ) : (
            matches.map((student) => (
              <li key={student.id}>
                <button
                  type="button"
                  data-slot="student-option"
                  onClick={() => {
                    setQuery("");
                    void navigate(`/chats/${student.user_id}`);
                  }}
                  className="flex w-full items-center gap-2 px-3 py-2 text-left text-sm hover:bg-neutral-100"
                >
                  <UserAvatar
                    name={student.name}
                    className="size-6"
                    fallbackClassName="bg-mist text-[10px] text-neutral-600"
                  />
                  <span className="truncate">{student.name}</span>
                </button>
              </li>
            ))
          )}
        </ul>
      )}
    </div>
  );
}
