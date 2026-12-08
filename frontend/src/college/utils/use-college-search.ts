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
  // only search once typing pauses, not on every keystroke
  const debouncedQuery = useDebouncedSearch(query);
  const typed = query.trim() !== "";
  // an emptied box shows the full list right away instead of waiting out the debounce
  const searching = typed && debouncedQuery !== "";

  const list = useListGlobalColleges();

  const search = useSearchGlobalColleges(
    { query: debouncedQuery },
    // keep showing the last results while the next search loads, so the list doesn't flash "Loading..."
    { query: { enabled: searching, placeholderData: keepPreviousData } },
  );

  const colleges: GlobalCollege[] = (searching ? search.data : list.data) ?? [];

  // the shown results are about to change: typing hasn't settled yet, or a newer
  // search is loading behind the previous results (the first search shows a skeleton instead)
  const pending =
    (typed && query.trim() !== debouncedQuery) ||
    (searching && search.isFetching && !search.isLoading);

  // refetch both the full list and the current search so neither goes stale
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
