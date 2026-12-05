import { flushSync } from "react-dom";
import {
  notifyManager,
  type InfiniteData,
  type QueryClient,
} from "@tanstack/react-query";
import { getListChatMessagesQueryKey } from "../api/endpoints";
import type { ChatMessage, ChatMessagePage } from "../api/models";

export const POLL_INTERVAL_MS = 5000;

// Feature flag for the assistant, set from AGENT_ENABLED at build time.
export const AGENT_ENABLED = import.meta.env.VITE_AGENT_ENABLED === "true";

// Route id for the assistant conversation at /chats/assistant.
export const ASSISTANT_CHAT_ID = "assistant";

// Consecutive messages from one sender within this window share a bubble group.
const GROUP_GAP_MS = 5 * 60 * 1000;
// A gap this long (or a new day) starts a new section with a timestamp header.
const SECTION_GAP_MS = 60 * 60 * 1000;

// The open conversation's paged history.
export const getConversationQueryKey = (otherUserId: string) => [
  ...getListChatMessagesQueryKey(otherUserId),
  "infinite",
];

/**
 * Writes a new or edited message straight into the open conversation, without
 * waiting for a refetch, then runs `andThen` in the same frame the message
 * shows. That lets the typing indicator or the composer text give way to the
 * message in one step, rather than one frame apart.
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
    // Queued behind the cache's own notifications, and flushed synchronously
    // so React renders both together.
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

// Expects messages oldest first.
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
