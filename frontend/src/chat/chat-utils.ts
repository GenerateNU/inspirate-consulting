import { flushSync } from "react-dom";
import {
  notifyManager,
  type InfiniteData,
  type QueryClient,
} from "@tanstack/react-query";
import { getListChatMessagesQueryKey } from "../api/endpoints";
import type { ChatMessage, ChatMessagePage } from "../api/models";

export const POLL_INTERVAL_MS = 5000;

export const AGENT_ENABLED = import.meta.env.VITE_AGENT_ENABLED === "true";
export const ASSISTANT_CHAT_ID = "assistant";

const GROUP_GAP_MS = 5 * 60 * 1000;
const SECTION_GAP_MS = 60 * 60 * 1000;

// The open conversation's paged history
export const getConversationQueryKey = (otherUserId: string) => [
  ...getListChatMessagesQueryKey(otherUserId),
  "infinite",
];

/**
 * Writes a new or edited message straight into the open conversation, without
 * waiting for a refetch
 */
export function showMessage(
  queryClient: QueryClient,
  otherUserId: string,
  message: ChatMessage,
  andThen: () => void,
) {
  notifyManager.batch(() => {
    queryClient.setQueryData<InfiniteData<ChatMessagePage>>(
      getConversationQueryKey(otherUserId),
      (data) => {
        if (!data) return data;
        let found = false;
        const pages = data.pages.map((page) => ({
          ...page,
          messages:
            page.messages?.map((m) => {
              if (m.id !== message.id) return m;
              found = true;
              return message;
            }) ?? null,
        }));
        if (!found && pages[0]) {
          pages[0] = {
            ...pages[0],
            messages: [message, ...(pages[0].messages ?? [])],
          };
        }
        return { ...data, pages };
      },
    );
    // Queued behind the cache's own notifications
    notifyManager.schedule(() => flushSync(andThen));
  });
}

export interface MessageGroup {
  senderId: string;
  messages: ChatMessage[];
}

export type TimelineItem =
  | { kind: "separator"; key: string; at: Date }
  | { kind: "group"; key: string; group: MessageGroup };

const isSameDay = (a: Date, b: Date) =>
  a.getFullYear() === b.getFullYear() &&
  a.getMonth() === b.getMonth() &&
  a.getDate() === b.getDate();

export function buildTimeline(messages: ChatMessage[]): TimelineItem[] {
  const items: TimelineItem[] = [];
  let group: MessageGroup | null = null;
  let prev: Date | null = null;

  for (const message of messages) {
    const at = new Date(message.created_at);
    const gap = prev ? at.getTime() - prev.getTime() : Infinity;

    if (!prev || gap > SECTION_GAP_MS || !isSameDay(prev, at)) {
      items.push({ kind: "separator", key: `sep-${message.id}`, at });
      group = null;
    }
    if (!group || group.senderId !== message.sender_id || gap > GROUP_GAP_MS) {
      group = { senderId: message.sender_id, messages: [] };
      items.push({ kind: "group", key: message.id, group });
    }
    group.messages.push(message);
    prev = at;
  }

  return items;
}

export const formatTime = (date: Date) =>
  date.toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });

export function formatSectionHeader(date: Date) {
  const now = new Date();
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);

  if (isSameDay(date, now)) return `Today ${formatTime(date)}`;
  if (isSameDay(date, yesterday)) return `Yesterday ${formatTime(date)}`;

  const day = date.toLocaleDateString([], {
    month: "short",
    day: "numeric",
    year: date.getFullYear() === now.getFullYear() ? undefined : "numeric",
  });
  return `${day}, ${formatTime(date)}`;
}

export function formatListTime(date: Date) {
  const now = new Date();
  if (isSameDay(date, now)) return formatTime(date);

  const weekAgo = new Date(now);
  weekAgo.setDate(now.getDate() - 6);
  if (date > weekAgo) return date.toLocaleDateString([], { weekday: "short" });

  return date.toLocaleDateString([], { month: "short", day: "numeric" });
}
