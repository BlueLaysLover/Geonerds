"use client";

import { useState, useCallback, useEffect } from "react";
import { useWebSocket, WSMessage } from "@/context/WebSocketContext";

export type GamePhase = "idle" | "queuing" | "lobby" | "playing" | "finished";

interface PlayerProgress {
  uid: string;
  username: string;
  question_index: number;
  score: number;
  streak: number;
  finished: boolean;
}

interface Question {
  index: number;
  mode_id: string;
  payload: any;
  time_limit_ms: number;
  difficulty: number;
}

interface AnswerResult {
  uid: string;
  question_index: number;
  answer: string;
  correct_answer: string;
  correct: boolean;
  response_time_ms: number;
  score_delta: number;
  new_score: number;
  new_streak: number;
  finished: boolean;
}

interface ScoreEntry {
  uid: string;
  username?: string;
  score: number;
}

interface GameOverData {
  room_id: string;
  room_type: string;
  scoreboard: ScoreEntry[];
  names?: Record<string, string>;
  elo?: {
    winner: string;
    winner_name?: string;
    [uid: string]: any;
  };
}

export interface ChatMessage {
  uid: string;
  username: string;
  message: string;
  ts: number;
}

export function useGame() {
  const { send, subscribe, connected } = useWebSocket();

  const [phase, setPhase] = useState<GamePhase>("idle");
  const [roomId, setRoomId] = useState<string>("");
  const [roomCode, setRoomCode] = useState<string>("");
  const [roomType, setRoomType] = useState<string>("");
  const [modeId, setModeId] = useState<string>("");
  const [questionsPerGame, setQuestionsPerGame] = useState(0);
  const [currentQuestion, setCurrentQuestion] = useState<Question | null>(null);
  const [questionStartTime, setQuestionStartTime] = useState<number>(0);
  const [score, setScore] = useState(0);
  const [streak, setStreak] = useState(0);
  const [lastResult, setLastResult] = useState<AnswerResult | null>(null);
  const [playerProgress, setPlayerProgress] = useState<Map<string, PlayerProgress>>(new Map());
  const [gameOverData, setGameOverData] = useState<GameOverData | null>(null);
  const [chatMessages, setChatMessages] = useState<ChatMessage[]>([]);
  const [error, setError] = useState<string>("");
  const [role, setRole] = useState<"player" | "spectator">("player");
  const [lobbyCountdown, setLobbyCountdown] = useState<number>(0);

  // Reset game state
  const reset = useCallback(() => {
    setPhase("idle");
    setRoomId("");
    setRoomCode("");
    setRoomType("");
    setModeId("");
    setQuestionsPerGame(0);
    setCurrentQuestion(null);
    setQuestionStartTime(0);
    setScore(0);
    setStreak(0);
    setLastResult(null);
    setPlayerProgress(new Map());
    setGameOverData(null);
    setChatMessages([]);
    setError("");
    setRole("player");
    setLobbyCountdown(0);
  }, []);

  // Join practice queue
  const joinPracticeQueue = useCallback((mode: string) => {
    reset();
    setModeId(mode);
    setPhase("queuing");
    send({ type: "join_matchmaking", game: mode });
  }, [send, reset]);

  // Join competitive queue
  const joinCompetitiveQueue = useCallback(() => {
    reset();
    setModeId("competitive");
    setPhase("queuing");
    send({ type: "join_competitive" });
  }, [send, reset]);

  // Create a new room (practice only)
  const createRoom = useCallback((modeId: string, isPublic: boolean) => {
    reset();
    setModeId(modeId);
    send({ type: "create_room", payload: { mode_id: modeId, is_public: isPublic } });
  }, [send, reset]);

  // Join existing room
  const joinRoom = useCallback((roomId: string) => {
    reset();
    send({ type: "join_room", payload: { room_id: roomId } });
  }, [send, reset]);

  // Join room by short code
  const joinRoomByCode = useCallback((code: string) => {
    reset();
    send({ type: "join_room_code", payload: { room_code: code.toUpperCase() } });
  }, [send, reset]);

  // Leave room
  const leaveRoom = useCallback(() => {
    send({ type: "leave_room" });
    reset();
  }, [send, reset]);

  // Leave queue
  const leaveQueue = useCallback(() => {
    send({ type: "leave_matchmaking", game: modeId });
    reset();
  }, [send, modeId, reset]);

  // Submit answer
  const submitAnswer = useCallback((answer: string) => {
    if (!currentQuestion) return;
    send({
      type: "answer",
      payload: {
        question_index: currentQuestion.index,
        answer: answer,
      },
    });
  }, [send, currentQuestion]);

  // Send chat message
  const sendChat = useCallback((message: string) => {
    send({ type: "chat", payload: { message } });
  }, [send]);

  // Subscribe to WS events
  useEffect(() => {
    const unsubs: (() => void)[] = [];

    unsubs.push(subscribe("QUEUE_JOINED", () => {
      setPhase("queuing");
    }));

    unsubs.push(subscribe("QUEUE_LEFT", () => {
      setPhase("idle");
    }));

    unsubs.push(subscribe("ROOM_CREATED", (msg: WSMessage) => {
      const p = msg.payload;
      setRoomId(p.room_id);
      setRoomCode(p.room_code || "");
      setRoomType(p.room_type);
      setModeId(p.mode_id);
      setQuestionsPerGame(p.questions_per_game || 0);
      setPhase("lobby");
    }));

    unsubs.push(subscribe("ROOM_JOINED", (msg: WSMessage) => {
      const p = msg.payload;
      setRoomId(p.room_id);
      setRoomCode(p.room_code || "");
      setModeId(p.mode_id);
      setRoomType(p.room_type);
      setRole(p.role || "player");
      if (p.phase === "in_round") {
        setPhase("playing");
      } else {
        setPhase("lobby");
      }
    }));

    unsubs.push(subscribe("ROOM_LEFT", () => {
      reset();
    }));

    unsubs.push(subscribe("LOBBY_COUNTDOWN", (msg: WSMessage) => {
      setLobbyCountdown(msg.payload?.seconds || 0);
    }));

    unsubs.push(subscribe("GAME_STARTING", (msg: WSMessage) => {
      const p = msg.payload;
      setQuestionsPerGame(p.questions_per_game || 0);
      setPhase("playing");
    }));

    unsubs.push(subscribe("QUESTION", (msg: WSMessage) => {
      setCurrentQuestion(msg.payload);
      setQuestionStartTime(Date.now());
      setLastResult(null);
    }));

    unsubs.push(subscribe("ANSWER_RESULT", (msg: WSMessage) => {
      const result: AnswerResult = msg.payload;
      setLastResult(result);
      setScore(result.new_score);
      setStreak(result.new_streak);
    }));

    unsubs.push(subscribe("PLAYER_PROGRESS", (msg: WSMessage) => {
      const p: PlayerProgress = msg.payload;
      setPlayerProgress((prev) => {
        const next = new Map(prev);
        next.set(p.uid, p);
        return next;
      });
    }));

    unsubs.push(subscribe("GAME_OVER", (msg: WSMessage) => {
      setGameOverData(msg.payload);
      setPhase("finished");
    }));

    unsubs.push(subscribe("CHAT_MESSAGE", (msg: WSMessage) => {
      const cm: ChatMessage = msg.payload;
      setChatMessages((prev) => [...prev.slice(-99), cm]);
    }));

    unsubs.push(subscribe("PLAYER_JOINED", () => {
      // Could update player list
    }));

    unsubs.push(subscribe("PLAYER_LEFT", () => {
      // Could update player list
    }));

    unsubs.push(subscribe("error", (msg: WSMessage) => {
      setError(msg.error || "Unknown error");
    }));

    return () => unsubs.forEach((u) => u());
  }, [subscribe, reset]);

  return {
    phase,
    roomId,
    roomCode,
    roomType,
    modeId,
    questionsPerGame,
    currentQuestion,
    questionStartTime,
    score,
    streak,
    lastResult,
    playerProgress,
    gameOverData,
    chatMessages,
    error,
    connected,
    role,
    lobbyCountdown,
    joinPracticeQueue,
    joinCompetitiveQueue,
    createRoom,
    joinRoomByCode,
    joinRoom,
    leaveRoom,
    leaveQueue,
    submitAnswer,
    sendChat,
    reset,
  };
}
