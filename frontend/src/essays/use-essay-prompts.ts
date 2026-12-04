import { useQueries } from "@tanstack/react-query";

import {
  getListEssayPromptsQueryOptions,
  getListGeneralEssayPromptsQueryOptions,
} from "../api/endpoints";
import type { EssayPrompt } from "../api/models";

export type PromptMap = Record<string, EssayPrompt>;

// Resolves every essay's prompt, whether it's scoped to a college or general
// (e.g. the Common App personal statement).
export function useEssayPrompts(collegeIds: number[]) {
  const results = useQueries({
    queries: [
      getListGeneralEssayPromptsQueryOptions(),
      ...collegeIds.map((id) => getListEssayPromptsQueryOptions(id)),
    ],
  });

  const prompts: PromptMap = {};
  for (const result of results) {
    for (const prompt of result.data ?? []) {
      prompts[prompt.id] = prompt;
    }
  }

  const error = results.find((r) => r.error)?.error;
  const isLoading = results.some((r) => r.isLoading);

  return { prompts, isLoading, error };
}
