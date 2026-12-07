import { useEffect, useMemo, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { useInfiniteQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft } from "lucide-react";
import {
  getListChatMessagesQueryKey,
  getListChatsQueryKey,
  listChatMessages,
  sendChatTyping,
  useCreateChatMessage,
  useMarkChatRead,
} from "../api/endpoints";
import type { ChatMessage } from "../api/models";
import { cn } from "../lib/utils";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import UserAvatar from "@/components/user-avatar";
import {
  POLL_INTERVAL_MS,
  buildTimeline,
  formatSectionHeader,
  formatTime,
  getConversationQueryKey,
  showMessage,
  type MessageGroup,
} from "./chat-utils";
import ChatComposer from "./chat-composer";
import { GLIDE_ANCHOR, useBottomGlide } from "./use-bottom-glide";
import { TYPING_PING_MS } from "./use-chat-events";
import { ErrorMessage } from "@/components/ui/error-message";

const PAGE_SIZE = 30;

interface ConversationProps {
  currentUserId: string | null;
  otherUserId: string;
  otherUserName: string;
  otherUserPfpKey?: string | null;
  otherUserPfpUrl?: string | null;
  nameLoading: boolean;
  live: boolean;
  otherUserTyping: boolean;
}

export default function Conversation({
  currentUserId,
  otherUserId,
  otherUserName,
  otherUserPfpKey,
  otherUserPfpUrl,
  nameLoading,
  live,
  otherUserTyping,
}: ConversationProps) {
  const queryClient = useQueryClient();
  const scrollerRef = useRef<HTMLDivElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);
  const topSentinelRef = useRef<HTMLDivElement>(null);
  useBottomGlide(scrollerRef, contentRef);

  // Messages sent after the conversation opened fade in; history doesn't.
  const [openedAt] = useState(() => Date.now());
  const isFresh = (m: ChatMessage) => Date.parse(m.created_at) > openedAt;

  const messagesQuery = useInfiniteQuery({
    queryKey: getConversationQueryKey(otherUserId),
    queryFn: ({ pageParam, signal }) =>
      listChatMessages(
        otherUserId,
        { limit: PAGE_SIZE, cursor: pageParam },
        { signal },
      ),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (lastPage) => lastPage.next_cursor ?? undefined,
    refetchInterval: live ? false : POLL_INTERVAL_MS,
  });
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = messagesQuery;

  // Pages arrive newest first; flip to oldest first for display.
  const messages = useMemo(() => {
    const seen = new Set<string>();
    const all: ChatMessage[] = [];
    for (const page of messagesQuery.data?.pages ?? []) {
      for (const m of page.messages ?? []) {
        if (!seen.has(m.id)) {
          seen.add(m.id);
          all.push(m);
        }
      }
    }
    return all.reverse();
  }, [messagesQuery.data]);

  const timeline = useMemo(() => buildTimeline(messages), [messages]);

  const invalidateChat = () => {
    void queryClient.invalidateQueries({
      queryKey: getListChatMessagesQueryKey(otherUserId),
    });
    void queryClient.invalidateQueries({ queryKey: getListChatsQueryKey() });
  };

  // Load older messages when the top of the history scrolls into view.
  useEffect(() => {
    const sentinel = topSentinelRef.current;
    if (!sentinel || !hasNextPage) return;

    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting && !isFetchingNextPage) void fetchNextPage();
      },
      { root: scrollerRef.current, rootMargin: "200px 0px 0px 0px" },
    );
    observer.observe(sentinel);
    return () => observer.disconnect();
  }, [hasNextPage, isFetchingNextPage, fetchNextPage]);

  // Mark the chat read once per newest unread message, so the request isn't
  // repeated while the refetch that clears read_at is still in flight.
  const { mutate: markRead } = useMarkChatRead();
  const markedUnreadIdRef = useRef<string | null>(null);
  const latestUnreadId = messages.findLast(
    (m) => m.sender_id === otherUserId && m.read_at === null,
  )?.id;

  useEffect(() => {
    if (!latestUnreadId || markedUnreadIdRef.current === latestUnreadId) return;
    markedUnreadIdRef.current = latestUnreadId;
    markRead(
      { userId: otherUserId },
      {
        onSuccess: invalidateChat,
        onError: () => {
          markedUnreadIdRef.current = null;
        },
      },
    );
  }, [latestUnreadId, markRead, otherUserId]);

  const scrollToBottom = () => {
    // The scroller is column-reverse, so 0 is the bottom.
    scrollerRef.current?.scrollTo({ top: 0 });
  };

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <header className="flex items-center gap-4 border-b border-neutral-300 px-6 py-5 md:px-10">
        <Button
          asChild
          variant="ghost"
          size="icon"
          className="text-neutral-500 md:hidden"
        >
          <Link to="/chats" aria-label="Back to conversations">
            <ArrowLeft className="size-5" />
          </Link>
        </Button>
        {nameLoading ? (
          <HeaderSkeleton />
        ) : (
          <>
            <UserAvatar
              name={otherUserName}
              userId={otherUserId}
              pfpKey={otherUserPfpKey}
              src={otherUserPfpUrl}
              className="size-12"
              fallbackClassName="bg-mist text-sm text-neutral-600"
            />
            <h2 className="truncate text-2xl font-semibold">
              {otherUserName || " "}
            </h2>
          </>
        )}
      </header>

      <div
        ref={scrollerRef}
        className="flex min-h-0 flex-1 flex-col-reverse overflow-y-auto px-6 md:px-10"
      >
        <div ref={contentRef} className="flex flex-col py-6">
          <div className="flex flex-col gap-6">
            <div ref={topSentinelRef} />
            {isFetchingNextPage && <MessagesSkeleton rows={2} />}
            {messagesQuery.isLoading && <MessagesSkeleton rows={5} />}
            <ErrorMessage
              variant="banner"
              title="Couldn't load messages"
              error={messagesQuery.error}
              onRetry={messagesQuery.refetch}
            />
            {messagesQuery.isSuccess && messages.length === 0 && (
              <ConversationStart name={otherUserName} />
            )}

            {timeline.map((item) =>
              item.kind === "separator" ? (
                <p
                  key={item.key}
                  {...GLIDE_ANCHOR}
                  className="text-center text-sm text-neutral-400"
                >
                  {formatSectionHeader(item.at)}
                </p>
              ) : item.group.senderId === currentUserId ? (
                <SentGroup
                  key={item.key}
                  group={item.group}
                  isFresh={isFresh}
                />
              ) : (
                <ReceivedGroup
                  key={item.key}
                  group={item.group}
                  senderId={otherUserId}
                  senderName={otherUserName}
                  senderPfpKey={otherUserPfpKey}
                  senderPfpUrl={otherUserPfpUrl}
                  isFresh={isFresh}
                />
              ),
            )}
          </div>

          {/* Outside the gap above, so it takes no space while hidden. */}
          <div aria-live="polite">
            {otherUserTyping && <TypingIndicator name={otherUserName} />}
          </div>
        </div>
      </div>

      <Composer
        recipientId={otherUserId}
        onSent={() => {
          invalidateChat();
          scrollToBottom();
        }}
      />
    </div>
  );
}

// Stands in for a whole conversation while we work out which one to open.
export function ConversationSkeleton() {
  return (
    <div aria-busy className="flex min-h-0 flex-1 flex-col">
      <header className="flex items-center gap-4 border-b border-neutral-300 px-6 py-5 md:px-10">
        <HeaderSkeleton />
      </header>
      <div className="flex min-h-0 flex-1 flex-col justify-end overflow-hidden px-6 py-6 md:px-10">
        <MessagesSkeleton rows={5} />
      </div>
      <div className="px-6 pt-2 pb-6 md:px-10">
        <Skeleton className="h-16 w-full rounded-xl" />
      </div>
    </div>
  );
}

function HeaderSkeleton() {
  return (
    <div aria-label="Loading conversation" className="flex items-center gap-4">
      <Skeleton className="size-12 rounded-full" />
      <Skeleton className="h-7 w-48" />
    </div>
  );
}

// Shown in place of history when two people haven't talked yet.
function ConversationStart({ name }: { name: string }) {
  return (
    <div className="flex flex-col items-center py-10 text-center">
      <UserAvatar
        name={name}
        className="size-16"
        fallbackClassName="bg-mist text-lg text-neutral-600"
      />
      <p className="mt-4 text-lg font-semibold text-neutral-900">
        {name || "New conversation"}
      </p>
      <p className="mt-1 max-w-sm text-sm text-neutral-500">
        {name
          ? `This is the start of your conversation with ${name}. Say hello!`
          : "This is the start of your conversation. Say hello!"}
      </p>
    </div>
  );
}

// Placeholder bubbles that alternate sides, like a real conversation.
function MessagesSkeleton({ rows }: { rows: number }) {
  const widths = ["w-48", "w-72", "w-40", "w-64", "w-56"];
  return (
    <div aria-label="Loading messages" className="flex flex-col gap-4">
      {Array.from({ length: rows }, (_, i) =>
        i % 2 === 0 ? (
          <div key={i} className="flex items-end gap-3">
            <Skeleton className="size-10 rounded-full" />
            <Skeleton className={cn("h-12 rounded-lg", widths[i % 5])} />
          </div>
        ) : (
          <Skeleton
            key={i}
            className={cn("h-12 self-end rounded-lg", widths[i % 5])}
          />
        ),
      )}
    </div>
  );
}

// Sized like a one-line message, so the reply that replaces it lands in the
// same spot.
function TypingIndicator({ name }: { name: string }) {
  return (
    <div className="flex items-end gap-3 pt-6">
      <UserAvatar
        name={name}
        className="size-10"
        fallbackClassName="bg-mist text-xs text-neutral-600"
      />
      <div className="flex h-12.5 origin-bottom-left animate-in items-center gap-1.5 rounded-lg border border-neutral-200 bg-white px-5 duration-200 ease-out fade-in-0 zoom-in-90 motion-reduce:animate-none">
        {[0, 160, 320].map((delay) => (
          <span
            key={delay}
            aria-hidden
            className="size-2 animate-typing-dot rounded-full bg-neutral-400 motion-reduce:animate-none"
            style={{ animationDelay: `${delay}ms` }}
          />
        ))}
        <span className="sr-only">{name || "They"} is typing</span>
      </div>
    </div>
  );
}

function Bubble({
  message,
  sent,
  fresh,
}: {
  message: ChatMessage;
  sent: boolean;
  fresh: boolean;
}) {
  return (
    <div
      className={cn(
        "max-w-[min(32rem,85%)] rounded-lg px-5 py-3 break-words whitespace-pre-wrap",
        sent
          ? "bg-forest text-white"
          : "border border-neutral-200 bg-white text-neutral-900",
        fresh &&
          "animate-in duration-200 ease-out fade-in-0 motion-reduce:animate-none",
      )}
    >
      {message.message}
    </div>
  );
}

function ReceivedGroup({
  group,
  senderId,
  senderName,
  senderPfpKey,
  senderPfpUrl,
  isFresh,
}: {
  group: MessageGroup;
  senderId: string;
  senderName: string;
  senderPfpKey?: string | null;
  senderPfpUrl?: string | null;
  isFresh: (message: ChatMessage) => boolean;
}) {
  const last = group.messages[group.messages.length - 1];

  return (
    <div {...GLIDE_ANCHOR} className="flex flex-col gap-1">
      <div className="flex items-end gap-3">
        <UserAvatar
          name={senderName}
          userId={senderId}
          pfpKey={senderPfpKey}
          src={senderPfpUrl}
          className="size-10"
          fallbackClassName="bg-mist text-xs text-neutral-600"
        />
        <div className="flex min-w-0 flex-1 flex-col items-start gap-2">
          <span className="text-sm text-neutral-600">{senderName}</span>
          {group.messages.map((m) => (
            <Bubble key={m.id} message={m} sent={false} fresh={isFresh(m)} />
          ))}
        </div>
      </div>
      <span className="pl-13 text-xs text-neutral-400">
        {formatTime(new Date(last.created_at))}
      </span>
    </div>
  );
}

function SentGroup({
  group,
  isFresh,
}: {
  group: MessageGroup;
  isFresh: (message: ChatMessage) => boolean;
}) {
  const last = group.messages[group.messages.length - 1];

  return (
    <div {...GLIDE_ANCHOR} className="flex flex-col items-end gap-2">
      {group.messages.map((m) => (
        <Bubble key={m.id} message={m} sent fresh={isFresh(m)} />
      ))}
      <span className="text-xs text-neutral-400">
        {last.read_at && <span className="text-neutral-500">Read · </span>}
        {formatTime(new Date(last.created_at))}
      </span>
    </div>
  );
}

function Composer({
  recipientId,
  onSent,
}: {
  recipientId: string;
  onSent: () => void;
}) {
  const queryClient = useQueryClient();
  const [text, setText] = useState("");
  const createMessage = useCreateChatMessage();
  const canSend = text.trim() !== "" && !createMessage.isPending;

  const lastTypingPingRef = useRef(0);
  const handleChange = (value: string) => {
    setText(value);
    const now = Date.now();
    if (value.trim() && now - lastTypingPingRef.current >= TYPING_PING_MS) {
      lastTypingPingRef.current = now;
      sendChatTyping(recipientId).catch(() => {});
    }
  };

  const send = () => {
    createMessage.mutate(
      { data: { recipient_id: recipientId, message: text.trim() } },
      {
        // Clear the box in the same frame the message appears.
        onSuccess: (message) =>
          showMessage(queryClient, recipientId, message, () => {
            setText("");
            lastTypingPingRef.current = 0;
            onSent();
          }),
      },
    );
  };

  return (
    <ChatComposer
      value={text}
      onChange={handleChange}
      onSend={send}
      canSend={canSend}
      sending={createMessage.isPending}
      placeholder="Your message..."
      inputLabel="Message"
      sendLabel="Send message"
      error={
        <ErrorMessage
          error={createMessage.error}
          prefix="Couldn't send"
          className="mt-2"
        />
      }
    />
  );
}
