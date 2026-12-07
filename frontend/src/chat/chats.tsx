import { useEffect, useState } from "react";
import {
  Navigate,
  useLocation,
  useNavigate,
  useParams,
} from "react-router-dom";
import { MessagesSquare, SquarePen } from "lucide-react";
import { useFetchUser, useListChats } from "../api/endpoints";
import { CurrentUserRole } from "../api/models";
import { useAuthContext } from "../contexts/use-auth-context";
import { cn } from "../lib/utils";
import { Button } from "@/components/ui/button";
import AssistantConversation from "./assistant-conversation";
import ChatList from "./chat-list";
import Conversation, { ConversationSkeleton } from "./conversation";
import {
  AGENT_ENABLED,
  ASSISTANT_CHAT_ID,
  POLL_INTERVAL_MS,
} from "./chat-utils";
import { useChatEvents } from "./use-chat-events";
const SIDE_BY_SIDE = "(min-width: 768px)";

export default function Chats() {
  const { userId } = useParams();
  const navigate = useNavigate();
  const [composing, setComposing] = useState(false);
  const { userID: currentUserId, role } = useAuthContext();
  const isCounselor = role === CurrentUserRole.counselor;
  // The assistant is counselor-only and behind the AGENT_ENABLED flag.
  const showAssistant = AGENT_ENABLED && isCounselor;
  const isAssistant = userId === ASSISTANT_CHAT_ID;

  const { live, typingUserIds } = useChatEvents(currentUserId);

  // Live events refresh the list; poll only while the stream is down.
  const chatsQuery = useListChats({
    query: { refetchInterval: live ? false : POLL_INTERVAL_MS },
  });
  const chats = chatsQuery.data ?? [];
  const selected = chats.find((c) => c.other_user_id === userId);

  const mostRecentId = chats[0]?.other_user_id;
  useEffect(() => {
    if (userId || !mostRecentId) return;
    if (!window.matchMedia(SIDE_BY_SIDE).matches) return;
    void navigate(`/chats/${mostRecentId}`, { replace: true });
  }, [userId, mostRecentId, navigate]);

  // A brand-new conversation isn't in the chat list yet: use the contact passed
  // by the new-chat search, or look it up when the URL was opened directly.
  const picked = useLocation().state as {
    name?: string;
    pfpKey?: string | null;
    pfpUrl?: string | null;
  } | null;
  const pickedName = picked?.name;
  const userQuery = useFetchUser(userId ?? "", {
    query: {
      enabled:
        !!userId &&
        !isAssistant &&
        !chatsQuery.isLoading &&
        !selected &&
        !pickedName,
    },
  });
  const otherUserName =
    selected?.other_user_name ?? pickedName ?? userQuery.data?.name ?? "";
  const nameLoading =
    !otherUserName && (chatsQuery.isLoading || userQuery.isLoading);
  const otherUserPfp = selected
    ? { key: selected.other_user_pfp_key, url: selected.other_user_pfp_url }
    : pickedName
      ? { key: picked?.pfpKey, url: picked?.pfpUrl }
      : { key: userQuery.data?.pfp_key, url: userQuery.data?.pfp_url };

  if (isAssistant && !showAssistant) return <Navigate to="/chats" replace />;

  return (
    <div className="flex min-h-0 flex-1 bg-paper">
      <aside
        className={cn(
          "min-h-0 w-full flex-col border-r border-neutral-200 md:flex md:w-80 md:shrink-0",
          userId ? "hidden" : "flex",
        )}
      >
        <ChatList
          chats={chats}
          currentUserId={currentUserId}
          isCounselor={isCounselor}
          showAssistant={showAssistant}
          typingUserIds={typingUserIds}
          isLoading={chatsQuery.isLoading}
          error={chatsQuery.error}
          onRetry={chatsQuery.refetch}
          composing={composing}
          onComposingChange={setComposing}
        />
      </aside>

      <section
        className={cn(
          "min-h-0 min-w-0 flex-1 flex-col md:flex",
          userId ? "flex" : "hidden",
        )}
      >
        {isAssistant ? (
          <AssistantConversation />
        ) : userId ? (
          <Conversation
            key={userId}
            currentUserId={currentUserId}
            otherUserId={userId}
            otherUserName={otherUserName}
            otherUserPfpKey={otherUserPfp.key}
            otherUserPfpUrl={otherUserPfp.url}
            nameLoading={nameLoading}
            live={live}
            otherUserTyping={typingUserIds.has(userId)}
          />
        ) : chatsQuery.isLoading || mostRecentId ? (
          <ConversationSkeleton />
        ) : (
          <NoConversationOpen
            listFailed={chatsQuery.isError}
            composing={composing}
            onNewMessage={() => setComposing(true)}
          />
        )}
      </section>
    </div>
  );
}

function NoConversationOpen({
  listFailed,
  composing,
  onNewMessage,
}: {
  listFailed: boolean;
  composing: boolean;
  onNewMessage: () => void;
}) {
  const title = composing
    ? "Who do you want to message?"
    : listFailed
      ? "No conversation open"
      : "Your messages will show up here";

  return (
    <div className="flex flex-1 flex-col items-center justify-center px-6 text-center">
      <div className="mb-5 flex size-16 items-center justify-center rounded-full bg-mist/40 text-forest">
        <MessagesSquare className="size-8" />
      </div>
      <h2 className="text-xl font-semibold text-neutral-900">{title}</h2>
      {!composing && (
        <Button
          className="mt-6 bg-forest text-white hover:bg-forest/90"
          onClick={onNewMessage}
        >
          <SquarePen />
          New message
        </Button>
      )}
    </div>
  );
}
