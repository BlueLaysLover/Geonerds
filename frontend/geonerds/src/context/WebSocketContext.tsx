"use client";

import React, { createContext, useContext, useRef, useState, useCallback, useEffect } from "react";
import { useAuth } from "./AuthContext";

const WS_BASE = process.env.NEXT_PUBLIC_WS_BASE || "ws://localhost:8080";

export interface WSMessage {
  type: string;
  payload?: any;
  error?: string;
}

export interface OnlineUser {
  uid: string;
  username: string;
}

interface WebSocketContextType {
  connected: boolean;
  send: (msg: { type: string; game?: string; payload?: any }) => void;
  lastMessage: WSMessage | null;
  subscribe: (type: string, handler: (msg: WSMessage) => void) => () => void;
  onlineUsers: OnlineUser[];
  /** True when the user is in an active competitive game (lobby/playing). Blocks all navigation. */
  competitiveLocked: boolean;
  /**
   * Immediately unlock competitive navigation on the client.
   * Use when the user intentionally cancels/leaves and you don't want the guard
   * to bounce them back to /competitive while the server response is in-flight.
   */
  unlockCompetitive: () => void;
}

const WebSocketContext = createContext<WebSocketContextType>({
  connected: false,
  send: () => {},
  lastMessage: null,
  subscribe: () => () => {},
  onlineUsers: [],
  competitiveLocked: false,
  unlockCompetitive: () => {},
});

export function WebSocketProvider({ children }: { children: React.ReactNode }) {
  const { uid, isLoggedIn, firebaseUser } = useAuth();
  const wsRef = useRef<WebSocket | null>(null);
  const [connected, setConnected] = useState(false);
  const [lastMessage, setLastMessage] = useState<WSMessage | null>(null);
  const [onlineUsers, setOnlineUsers] = useState<OnlineUser[]>([]);
  const [competitiveLocked, setCompetitiveLocked] = useState(false);
  const listenersRef = useRef<Map<string, Set<(msg: WSMessage) => void>>>(new Map());
  const reconnectTimerRef = useRef<NodeJS.Timeout | null>(null);

  const connect = useCallback(async () => {
    if (!uid) return;
    if (wsRef.current?.readyState === WebSocket.OPEN) return;

    // In production, send the Firebase ID token for verification.
    // In dev (ENV=DEV on the backend), uid query param is sufficient.
    let wsUrl = `${WS_BASE}/ws?uid=${uid}`;
    if (firebaseUser) {
      try {
        const idToken = await firebaseUser.getIdToken();
        wsUrl = `${WS_BASE}/ws?uid=${uid}&token=${encodeURIComponent(idToken)}`;
      } catch {
        // Fallback to uid-only (works in DEV mode)
        console.warn("[WS] Could not get Firebase ID token, using uid only");
      }
    }

    const ws = new WebSocket(wsUrl);

    ws.onopen = () => {
      console.log("[WS] Connected");
      setConnected(true);
    };

    ws.onmessage = (evt) => {
      try {
        const msg: WSMessage = JSON.parse(evt.data);
        setLastMessage(msg);

        // Track online users internally
        if (msg.type === "ONLINE_USERS" && msg.payload?.users) {
          setOnlineUsers(msg.payload.users);
        }

        // Track competitive game lock — lock navigation during queuing, lobby, and playing
        if (
          (msg.type === "ROOM_JOINED" || msg.type === "GAME_STARTING") &&
          msg.payload?.room_type === "competitive"
        ) {
          setCompetitiveLocked(true);
        }
        if (
          msg.type === "QUEUE_JOINED" &&
          msg.payload?.game === "competitive"
        ) {
          setCompetitiveLocked(true);
        }
        if (msg.type === "GAME_OVER" || msg.type === "ROOM_LEFT" || msg.type === "QUEUE_LEFT") {
          setCompetitiveLocked(false);
        }

        // Dispatch to subscribers
        const handlers = listenersRef.current.get(msg.type);
        if (handlers) {
          handlers.forEach((h) => h(msg));
        }

        // Also dispatch to wildcard subscribers
        const wildcardHandlers = listenersRef.current.get("*");
        if (wildcardHandlers) {
          wildcardHandlers.forEach((h) => h(msg));
        }
      } catch (err) {
        console.error("[WS] Parse error:", err);
      }
    };

    ws.onclose = () => {
      console.log("[WS] Disconnected");
      setConnected(false);
      wsRef.current = null;

      // Reconnect after 3 seconds
      if (uid) {
        reconnectTimerRef.current = setTimeout(() => connect(), 3000);
      }
    };

    ws.onerror = (err) => {
      console.error("[WS] Error:", err);
      ws.close();
    };

    wsRef.current = ws;
  }, [uid, firebaseUser]);

  useEffect(() => {
    if (isLoggedIn && uid) {
      connect();
    }
    return () => {
      if (reconnectTimerRef.current) clearTimeout(reconnectTimerRef.current);
      wsRef.current?.close();
    };
  }, [isLoggedIn, uid, connect]);

  const send = useCallback((msg: { type: string; game?: string; payload?: any }) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(msg));
    } else {
      console.warn("[WS] Not connected, message dropped:", msg);
    }
  }, []);

  const subscribe = useCallback((type: string, handler: (msg: WSMessage) => void) => {
    if (!listenersRef.current.has(type)) {
      listenersRef.current.set(type, new Set());
    }
    listenersRef.current.get(type)!.add(handler);

    return () => {
      listenersRef.current.get(type)?.delete(handler);
    };
  }, []);

  const unlockCompetitive = useCallback(() => {
    setCompetitiveLocked(false);
  }, []);

  return (
    <WebSocketContext.Provider value={{ connected, send, lastMessage, subscribe, onlineUsers, competitiveLocked, unlockCompetitive }}>
      {children}
    </WebSocketContext.Provider>
  );
}

export function useWebSocket() {
  return useContext(WebSocketContext);
}
