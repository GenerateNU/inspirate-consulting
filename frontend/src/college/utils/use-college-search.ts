import { useState } from "react";
import { keepPreviousData } from "@tanstack/react-query";

import {
  useListGlobalColleges,
  useSearchGlobalColleges,
} from "../../api/endpoints";
import type { GlobalCollege } from "../../api/models";
import { useDebouncedSearch } from "../../media/shared/hooks/use-debounced-search";

// shared state for the college list pages:
// shows every college until the user types a query, then shows the search results instead
export function useCollegeSearch() {
  const [query, setQuery] = useState("");
  const debouncedQuery = useDebouncedSearch(query);
  const typed = query.trim() !== "";
  const searching = typed && debouncedQuery !== "";

  const list = useListGlobalColleges();

  const search = useSearchGlobalColleges(
    { query: debouncedQuery },
    { query: { enabled: searching, placeholderData: keepPreviousData } },
  );

  const colleges: GlobalCollege[] = (searching ? search.data : list.data) ?? [];

  const pending =
    (typed && query.trim() !== debouncedQuery) ||
    (searching && search.isFetching && !search.isLoading);

  const refetch = async () => {
    await list.refetch();
    if (searching) await search.refetch();
  };

  return {
    query,
    setQuery,
    searching,
    colleges,
    isLoading: list.isLoading,
    error: list.error,
    searchLoading: search.isLoading,
    pending,
    searchError: search.error,
    refetch,
  };
}

export type CollegeSearchState = ReturnType<typeof useCollegeSearch>;
