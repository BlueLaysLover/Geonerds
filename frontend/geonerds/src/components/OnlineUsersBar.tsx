"use client";

import { useWebSocket } from "@/context/WebSocketContext";
import { useAuth } from "@/context/AuthContext";

export default function OnlineUsersBar() {
  const { onlineUsers } = useWebSocket();
  const { uid } = useAuth();

  if (onlineUsers.length === 0) return null;

  return (
    <div
      className="border-b px-4 py-2 flex items-center gap-3 overflow-x-auto"
      style={{ backgroundColor: "var(--bg-secondary)", borderColor: "var(--border)" }}
    >
      <span className="text-xs font-semibold uppercase tracking-wider flex-shrink-0" style={{ color: "var(--text-muted)" }}>
        Online ({onlineUsers.length})
      </span>
      <div className="flex items-center gap-2">
        {onlineUsers.map((u) => {
          const isMe = u.uid === uid;
          const initial = (u.username || "?").charAt(0).toUpperCase();
          return (
            <div
              key={u.uid}
              className="flex items-center gap-1.5 px-2 py-1 rounded-lg flex-shrink-0"
              style={{
                backgroundColor: isMe ? "var(--accent-muted)" : "var(--bg-card)",
              }}
              title={u.username}
            >
              <div
                className="w-6 h-6 rounded-full flex items-center justify-center text-xs font-bold flex-shrink-0"
                style={{
                  backgroundColor: isMe ? "var(--accent)" : "var(--border)",
                  color: isMe ? "var(--bg-primary)" : "var(--text-primary)",
                }}
              >
                {initial}
              </div>
              <span
                className="text-xs font-medium"
                style={{ color: isMe ? "var(--accent)" : "var(--text-secondary)" }}
              >
                {u.username}{isMe ? " (You)" : ""}
              </span>
            </div>
          );
        })}
      </div>
    </div>
  );
}
