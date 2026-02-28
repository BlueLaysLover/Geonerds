"use client";

import { useState, useRef, useEffect } from "react";

export interface ChatMessage {
  uid: string;
  username: string;
  message: string;
  ts: number;
}

interface ChatPanelProps {
  messages: ChatMessage[];
  onSend: (message: string) => void;
  currentUid: string;
  disabled?: boolean;
  placeholder?: string;
}

export default function ChatPanel({ messages, onSend, currentUid, disabled, placeholder }: ChatPanelProps) {
  const [input, setInput] = useState("");
  const scrollRef = useRef<HTMLDivElement>(null);

  // Auto-scroll to bottom on new messages
  useEffect(() => {
    if (scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight;
    }
  }, [messages.length]);

  const handleSend = () => {
    const trimmed = input.trim();
    if (!trimmed || disabled) return;
    onSend(trimmed);
    setInput("");
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  };

  const formatTime = (ts: number) => {
    const d = new Date(ts);
    return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  };

  return (
    <div
      className="flex flex-col rounded-xl border overflow-hidden"
      style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)", height: 320 }}
    >
      {/* Header */}
      <div
        className="px-4 py-2.5 border-b flex items-center gap-2"
        style={{ borderColor: "var(--border)", backgroundColor: "var(--bg-secondary)" }}
      >
        <span className="text-sm">💬</span>
        <span className="text-xs font-semibold uppercase tracking-wider" style={{ color: "var(--text-muted)" }}>
          Room Chat
        </span>
        <span className="text-xs ml-auto" style={{ color: "var(--text-muted)" }}>
          {messages.length} msgs
        </span>
      </div>

      {/* Messages */}
      <div ref={scrollRef} className="flex-1 overflow-y-auto px-3 py-2 space-y-1.5" style={{ minHeight: 0 }}>
        {messages.length === 0 && (
          <div className="flex items-center justify-center h-full">
            <p className="text-xs" style={{ color: "var(--text-muted)" }}>No messages yet. Say hi! 👋</p>
          </div>
        )}
        {messages.map((msg, idx) => {
          const isMe = msg.uid === currentUid;
          return (
            <div key={idx} className={`flex flex-col ${isMe ? "items-end" : "items-start"}`}>
              <div className="flex items-baseline gap-1.5 mb-0.5">
                <span
                  className="text-xs font-medium"
                  style={{ color: isMe ? "var(--accent)" : "var(--info)" }}
                >
                  {isMe ? "You" : msg.username}
                </span>
                <span className="text-[10px]" style={{ color: "var(--text-muted)" }}>
                  {formatTime(msg.ts)}
                </span>
              </div>
              <div
                className="px-3 py-1.5 rounded-lg text-sm max-w-[85%] break-words"
                style={{
                  backgroundColor: isMe ? "var(--accent-muted)" : "var(--bg-hover)",
                  color: isMe ? "var(--accent)" : "var(--text-secondary)",
                }}
              >
                {msg.message}
              </div>
            </div>
          );
        })}
      </div>

      {/* Input */}
      <div className="px-3 py-2 border-t flex gap-2" style={{ borderColor: "var(--border)" }}>
        <input
          type="text"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={handleKeyDown}
          disabled={disabled}
          placeholder={placeholder || "Type a message..."}
          maxLength={200}
          className="flex-1 px-3 py-1.5 rounded-lg text-sm border-0 outline-none"
          style={{
            backgroundColor: "var(--bg-primary)",
            color: "var(--text-primary)",
            opacity: disabled ? 0.5 : 1,
          }}
        />
        <button
          onClick={handleSend}
          disabled={disabled || !input.trim()}
          className="px-3 py-1.5 rounded-lg text-sm font-medium cursor-pointer border-0 transition-opacity"
          style={{
            backgroundColor: "var(--accent)",
            color: "var(--bg-primary)",
            opacity: disabled || !input.trim() ? 0.4 : 1,
          }}
        >
          Send
        </button>
      </div>
    </div>
  );
}
