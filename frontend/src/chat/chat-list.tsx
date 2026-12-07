import { NavLink } from "react-router-dom";
import { MessagesSquare, SquarePen, X } from "lucide-react";
import type { ChatSummary } from "../api/models";
import { cn } from "../lib/utils";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { Skeleton } from "@/components/ui/skeleton";
import UserAvatar from "@/components/user-avatar";
import { AssistantAvatar } from "./assistant-conversation";
import { ASSISTANT_CHAT_ID, formatListTime } from "./chat-utils";
import { ErrorMessage } from "@/components/ui/error-message";
import NewChatSearch from "./new-chat-search";

interface ChatListProps {
  chats: ChatSummary[];
  currentUserId: string | null;
  isCounselor: boolean;
  showAssistant: boolean;
  typingUserIds: ReadonlySet<string>;
  isLoading: boolean;
  error: unknown;
  onRetry: () => unknown;
  composing: boolean;
  onComposingChange: (composing: boolean) => void;
}

export default function ChatList({
  chats,
  currentUserId,
  isCounselor,
  showAssistant,
  typingUserIds,
  isLoading,
  error,
  onRetry,
  composing,
  onComposingChange,
}: ChatListProps) {
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex items-center justify-between gap-3 border-b border-neutral-200 px-5 py-5">
        <h1 className="text-2xl font-semibold">
          {composing ? "New message" : "Messages"}
        </h1>
        <Tooltip>
          <TooltipTrigger asChild>
            <Button
              variant="ghost"
              size="icon"
              aria-label={composing ? "Cancel new message" : "New message"}
              onClick={() => onComposingChange(!composing)}
              className="text-neutral-600"
            >
              {composing ? (
                <X className="size-5" />
              ) : (
                <SquarePen className="size-5" />
              )}
            </Button>
          </TooltipTrigger>
          <TooltipContent side="bottom" sideOffset={4}>
            {composing ? "Cancel" : "New message"}
          </TooltipContent>
        </Tooltip>
      </div>

      {composing ? (
        <NewChatSearch
          isCounselor={isCounselor}
          onClose={() => onComposingChange(false)}
        />
      ) : (
        <ul className="min-h-0 flex-1 overflow-y-auto">
          {showAssistant && (
            <li>
              <AssistantListItem />
            </li>
          )}
          {isLoading &&
            Array.from({ length: 4 }, (_, i) => (
              <li
                key={i}
                aria-label="Loading conversations"
                className="flex items-center gap-3 px-5 py-3"
              >
                <Skeleton className="size-10 rounded-full" />
                <div className="flex flex-1 flex-col gap-2">
                  <Skeleton className="h-4 w-1/2" />
                  <Skeleton className="h-3 w-4/5" />
                </div>
              </li>
            ))}
          {error != null && (
            <li className="p-5">
              <ErrorMessage
                variant="banner"
                title="Couldn't load conversations"
                error={error}
                onRetry={onRetry}
              />
            </li>
          )}
          {!isLoading && error == null && chats.length === 0 && (
            <li>
              <NoChats onNewMessage={() => onComposingChange(true)} />
            </li>
          )}
          {chats.map((chat) => (
            <li key={chat.other_user_id}>
              <ChatListItem
                chat={chat}
                currentUserId={currentUserId}
                typing={typingUserIds.has(chat.other_user_id)}
              />
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

function NoChats({ onNewMessage }: { onNewMessage: () => void }) {
  return (
    <div className="flex flex-col items-center px-8 py-12 text-center">
      <div className="mb-4 flex size-12 items-center justify-center rounded-full bg-mist/40 text-forest">
        <MessagesSquare className="size-6" />
      </div>
      <p className="font-medium text-neutral-900">No conversations yet</p>
      <Button
        variant="outline"
        size="sm"
        className="mt-5"
        onClick={onNewMessage}
      >
        <SquarePen />
        New message
      </Button>
    </div>
  );
}

function ChatListItem({
  chat,
  currentUserId,
  typing,
}: {
  chat: ChatSummary;
  currentUserId: string | null;
  typing: boolean;
}) {
  const unread = chat.unread_count > 0;
  const preview =
    chat.last_sender_id === currentUserId
      ? `You: ${chat.last_message}`
      : chat.last_message;

  return (
    <NavLink
      to={`/chats/${chat.other_user_id}`}
      className={({ isActive }) =>
        cn(
          "flex items-center gap-3 px-5 py-3 transition-colors hover:bg-neutral-100",
          isActive && "bg-neutral-100",
        )
      }
    >
      <UserAvatar
        name={chat.other_user_name}
        userId={chat.other_user_id}
        pfpKey={chat.other_user_pfp_key}
        src={chat.other_user_pfp_url}
        className="size-10"
        fallbackClassName="bg-mist text-xs text-neutral-600"
      />
      <div className="min-w-0 flex-1">
        <div className="flex items-baseline justify-between gap-2">
          <span className={cn("truncate", unread && "font-semibold")}>
            {chat.other_user_name}
          </span>
          <span className="shrink-0 text-xs text-neutral-400">
            {formatListTime(new Date(chat.last_message_at))}
          </span>
        </div>
        <div className="flex items-center justify-between gap-2">
          {typing ? (
            <span className="truncate text-sm text-forest italic">Typing…</span>
          ) : (
            <span
              className={cn(
                "truncate text-sm",
                unread ? "text-neutral-900" : "text-neutral-500",
              )}
            >
              {preview}
            </span>
          )}
          {unread && (
            <Badge className="bg-forest text-white">{chat.unread_count}</Badge>
          )}
        </div>
      </div>
    </NavLink>
  );
}

function AssistantListItem() {
  return (
    <NavLink
      to={`/chats/${ASSISTANT_CHAT_ID}`}
      className={({ isActive }) =>
        cn(
          "flex items-center gap-3 px-5 py-3 transition-colors hover:bg-neutral-100",
          isActive && "bg-neutral-100",
        )
      }
    >
      <AssistantAvatar className="size-10" />
      <div className="min-w-0 flex-1">
        <span className="truncate">Assistant</span>
        <p className="truncate text-sm text-neutral-500">
          Search your students' tasks and messages
        </p>
      </div>
    </NavLink>
  );
}
