import { useQuery } from "@tanstack/react-query";

import {
  fetchCounselors,
  getFetchCounselorsQueryKey,
} from "../../api/endpoints";
import type { CounselorListItem } from "../../api/models";

// Every counselor: for showing names and picking who to reassign a student to.
export function useAllCounselors() {
  return useQuery({
    // own key so this ({ all counselors }) can't collide with a single page's cache entry
    queryKey: [...getFetchCounselorsQueryKey(), "all"],
    queryFn: async ({ signal }) => {
      const counselors: CounselorListItem[] = [];
      let cursor: string | undefined;
      do {
        const page = await fetchCounselors({ cursor, limit: 10 }, { signal });
        counselors.push(...(page.counselors ?? []));
        cursor = page.next_cursor ?? undefined;
      } while (cursor);
      return counselors;
    },
  });
}
