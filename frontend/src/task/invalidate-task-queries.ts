import type { QueryClient } from "@tanstack/react-query";
import {
  getGetTodoItemStatsQueryKey,
  getGetTodoItemsQueryKey,
  getSearchTodoItemsQueryKey,
} from "@/api/endpoints";

// Refreshes every cached task list, search and count, for changes made
// elsewhere that the backend carries over to tasks (e.g. completing a module).
export function invalidateTaskQueries(queryClient: QueryClient) {
  return Promise.all(
    [
      getGetTodoItemsQueryKey(),
      getSearchTodoItemsQueryKey(),
      getGetTodoItemStatsQueryKey(),
    ].map((queryKey) => queryClient.invalidateQueries({ queryKey })),
  );
}
