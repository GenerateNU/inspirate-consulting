import { useEffect, useState } from "react";
import { useQueryClient, type QueryClient } from "@tanstack/react-query";
import {
  getListChatMessagesQueryKey,
  getListChatsQueryKey,
} from "../api/endpoints";
import type {
  ChatMessage,
  ChatReadEvent,
  ChatTypingEvent,
} from "../api/models";
import { showMessage } from "./chat-utils";

export const TYPING_PING_MS = 3000;
const TYPING_SHOWN_MS = 5000;
const EVENTS_URL = "/api/chats/events";

const RECONNECT_MIN_MS = 1000;
const RECONNECT_MAX_MS = 30_000;

// The server sends chat_heartbeat every 15 seconds on a quiet stream. Hearing
// nothing for longer means the connection is dead even if the browser hasn't
// noticed (a proxy can leave it hanging), so start a new one.
const HEARTBEAT_MS = 15_000;
const SILENT_LIMIT_MS = 2 * HEARTBEAT_MS + 5000;

const refreshConversation = (queryClient: QueryClient, otherUserId: string) => {
  void queryClient.invalidateQueries({
    queryKey: getListChatMessagesQueryKey(otherUserId),
  });
  void queryClient.invalidateQueries({ queryKey: getListChatsQueryKey() });
};

const refreshAllChats = (queryClient: QueryClient) =>
  void queryClient.invalidateQueries({
    predicate: ({ queryKey }) =>
      typeof queryKey[0] === "string" && queryKey[0].startsWith("/api/chats"),
  });

export interface ChatEvents {
  live: boolean;
  typingUserIds: ReadonlySet<string>;
}

/**
 * Subscribes to the current user's live chat events: new, edited and read
 * messages refresh the affected queries, and typing pings are tracked for
 * the indicator.
 */
export function useChatEvents(currentUserId: string | null): ChatEvents {
  const queryClient = useQueryClient();
  const [live, setLive] = useState(false);
  const [typingUntil, setTypingUntil] = useState<Map<string, number>>(
    () => new Map(),
  );

  useEffect(() => {
    if (!currentUserId) return;

    let source: EventSource | null = null;
    let reconnectTimer: ReturnType<typeof setTimeout> | undefined;
    let failures = 0;
    let lastHeard = 0;

    const stopTyping = (userId: string) =>
      setTypingUntil((prev) => {
        if (!prev.has(userId)) return prev;
        const next = new Map(prev);
        next.delete(userId);
        return next;
      });

    const parse = <T>(e: Event) => JSON.parse((e as MessageEvent).data) as T;

    const reconnectLater = () => {
      source?.close();
      setLive(false);
      const delay = Math.min(
        RECONNECT_MIN_MS * 2 ** failures,
        RECONNECT_MAX_MS,
      );
      failures++;
      reconnectTimer = setTimeout(connect, delay);
    };

    const connect = () => {
      source = new EventSource(EVENTS_URL);
      lastHeard = Date.now();

      for (const type of [
        "open",
        "chat_message",
        "chat_read",
        "chat_typing",
        "chat_resync",
        "chat_heartbeat",
      ]) {
        source.addEventListener(type, () => {
          lastHeard = Date.now();
        });
      }

      source.addEventListener("open", () => {
        setLive(true);
        if (failures > 0) refreshAllChats(queryClient);
        failures = 0;
      });

      source.addEventListener("chat_message", (e) => {
        const message = parse<ChatMessage>(e);
        const otherUserId =
          message.sender_id === currentUserId
            ? message.recipient_id
            : message.sender_id;
        // The indicator gives way to the message in one step.
        showMessage(queryClient, otherUserId, message, () =>
          stopTyping(message.sender_id),
        );
        refreshConversation(queryClient, otherUserId);
      });

      source.addEventListener("chat_read", (e) => {
        const read = parse<ChatReadEvent>(e);
        refreshConversation(
          queryClient,
          read.reader_id === currentUserId
            ? read.other_user_id
            : read.reader_id,
        );
      });

      source.addEventListener("chat_typing", (e) => {
        const { user_id } = parse<ChatTypingEvent>(e);
        setTypingUntil((prev) =>
          new Map(prev).set(user_id, Date.now() + TYPING_SHOWN_MS),
        );
      });

      source.addEventListener("chat_resync", () =>
        refreshAllChats(queryClient),
      );

      // The browser retries a dropped stream on its own; step in only once it
      // gives up.
      source.addEventListener("error", () => {
        if (source?.readyState === EventSource.CLOSED) reconnectLater();
      });
    };

    connect();
    const watchdog = setInterval(() => {
      if (
        source?.readyState !== EventSource.CLOSED &&
        Date.now() - lastHeard > SILENT_LIMIT_MS
      ) {
        reconnectLater();
      }
    }, HEARTBEAT_MS);

    return () => {
      clearInterval(watchdog);
      clearTimeout(reconnectTimer);
      source?.close();
      setLive(false);
    };
  }, [currentUserId, queryClient]);

  // Expire indicators whose pings stopped.
  useEffect(() => {
    if (typingUntil.size === 0) return;
    const soonest = Math.min(...typingUntil.values());
    const timer = setTimeout(
      () => {
        const now = Date.now();
        setTypingUntil(
          (prev) => new Map([...prev].filter(([, until]) => until > now)),
        );
      },
      Math.max(soonest - Date.now(), 0),
    );
    return () => clearTimeout(timer);
  }, [typingUntil]);

  return { live, typingUserIds: new Set(typingUntil.keys()) };
}
