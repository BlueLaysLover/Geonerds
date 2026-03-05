"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState, useCallback } from "react";
import { useAuth } from "@/context/AuthContext";
import { useGame } from "@/hooks/useGame";
import Navbar from "@/components/Navbar";
import ChatPanel from "@/components/ChatPanel";
import QuestionDisplay from "@/components/QuestionDisplay";
import ScoreBoard from "@/components/ScoreBoard";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080";

interface RoomInfo {
  room_id: string;
  room_code: string;
  mode_id: string;
  room_type: string;
  phase: string;
  player_count: number;
  max_players: number;
  is_public: boolean;
}

const modeIcons: Record<string, string> = {
  flag: "🏳️",
  capital: "🏛️",
  map: "🗺️",
  competitive: "⚔️",
};

const modeLabels: Record<string, string> = {
  flag: "Flag Mode",
  capital: "Capital Mode",
  map: "Map Mode",
  competitive: "Competitive",
};

const phaseLabels: Record<string, string> = {
  lobby: "In Lobby",
  in_round: "Playing",
  between_rounds: "Between Rounds",
  completed: "Completed",
};

const phaseColors: Record<string, string> = {
  lobby: "var(--accent)",
  in_round: "var(--warning)",
  between_rounds: "var(--info)",
  completed: "var(--text-muted)",
};

export default function RoomsPage() {
  const router = useRouter();
  const { uid, isLoggedIn } = useAuth();
  const game = useGame();

  const [rooms, setRooms] = useState<RoomInfo[]>([]);
  const [loading, setLoading] = useState(true);
  const [filter, setFilter] = useState<string>("all");
  const [inRoom, setInRoom] = useState(false);

  // Create room modal state
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [createMode, setCreateMode] = useState("flag");
  const [createIsPublic, setCreateIsPublic] = useState(true);

  // Join by code state
  const [joinCode, setJoinCode] = useState("");
  const [joinCodeError, setJoinCodeError] = useState("");

  useEffect(() => {
    if (!isLoggedIn) router.push("/");
  }, [isLoggedIn, router]);

  // Fetch rooms list periodically
  const fetchRooms = useCallback(async () => {
    try {
      const res = await fetch(`${API_BASE}/api/rooms`);
      if (res.ok) {
        const data = await res.json();
        setRooms(data.rooms || []);
      }
    } catch (err) {
      console.error("Failed to fetch rooms:", err);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchRooms();
    const interval = setInterval(fetchRooms, 5000);
    return () => clearInterval(interval);
  }, [fetchRooms]);

  // When game state transitions to playing/lobby/finished, mark us as "in a room"
  useEffect(() => {
    if (game.phase === "lobby" || game.phase === "playing" || game.phase === "finished") {
      setInRoom(true);
    } else if (game.phase === "idle") {
      setInRoom(false);
    }
  }, [game.phase]);

  const handleJoinRoom = (roomId: string) => {
    game.joinRoom(roomId);
  };

  const handleLeaveRoom = () => {
    game.leaveRoom();
    setInRoom(false);
  };

  const handleCreateRoom = () => {
    game.createRoom(createMode, createIsPublic);
    setShowCreateModal(false);
  };

  const handleJoinByCode = () => {
    const code = joinCode.trim().toUpperCase();
    if (code.length !== 5) {
      setJoinCodeError("Room code must be 5 characters");
      return;
    }
    setJoinCodeError("");
    game.joinRoomByCode(code);
  };

  // Filter rooms by mode
  const filteredRooms = filter === "all" ? rooms : rooms.filter((r) => r.mode_id === filter);

  // Group rooms by mode
  const groupedRooms: Record<string, RoomInfo[]> = {};
  for (const room of filteredRooms) {
    const key = room.mode_id;
    if (!groupedRooms[key]) groupedRooms[key] = [];
    groupedRooms[key].push(room);
  }

  // ─── In-Room View ─────────────────────────────────────────────────────
  if (inRoom && game.roomId) {
    return (
      <div className="min-h-screen" style={{ backgroundColor: "var(--bg-primary)" }}>
        <Navbar />
        <div className="max-w-4xl mx-auto px-4 py-8">
          {/* Room header */}
          <div className="flex items-center justify-between mb-6">
            <div>
              <div className="flex items-center gap-3">
                <h1 className="text-xl font-bold" style={{ color: "var(--text-primary)" }}>
                  Room
                </h1>
                {game.roomCode && (
                  <span
                    className="px-3 py-1 rounded-lg text-sm font-mono font-bold tracking-widest select-all cursor-pointer"
                    style={{ backgroundColor: "var(--accent-muted)", color: "var(--accent)", border: "1px dashed var(--accent)" }}
                    title="Click to select room code"
                  >
                    {game.roomCode}
                  </span>
                )}
              </div>
              <div className="flex items-center gap-2 mt-1">
                <span className="text-xs px-2 py-0.5 rounded-full" style={{ backgroundColor: "var(--accent-muted)", color: "var(--accent)" }}>
                  {game.role === "spectator" ? "👁 Spectating" : "🎮 Playing"}
                </span>
                {game.modeId && (
                  <span className="text-xs" style={{ color: "var(--text-muted)" }}>
                    {modeIcons[game.modeId]} {modeLabels[game.modeId] || game.modeId}
                  </span>
                )}
              </div>
            </div>
            <button
              onClick={handleLeaveRoom}
              className="px-4 py-2 rounded-lg text-sm cursor-pointer border"
              style={{ backgroundColor: "transparent", borderColor: "var(--danger)", color: "var(--danger)" }}
            >
              Leave Room
            </button>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
            {/* Main content area */}
            <div className="lg:col-span-2">
              {/* Lobby phase */}
              {game.phase === "lobby" && (
                <div className="animate-fade-in">
                  {/* Lobby header */}
                  <div className="text-center mb-8">
                    <div className="text-5xl mb-4 inline-block p-5 rounded-full" style={{ backgroundColor: "var(--bg-card)" }}>
                      🎮
                    </div>
                    <h2 className="text-xl font-bold mb-1" style={{ color: "var(--text-primary)" }}>
                      Waiting in Lobby
                    </h2>
                    {game.roomCode && (
                      <p className="text-sm mb-1" style={{ color: "var(--text-muted)" }}>
                        Share this code:{" "}
                        <span className="font-mono font-bold tracking-widest select-all" style={{ color: "var(--accent)" }}>
                          {game.roomCode}
                        </span>
                      </p>
                    )}
                    <p className="text-xs" style={{ color: "var(--text-muted)" }}>
                      {game.playerCount < 2
                        ? `Need at least 2 players to start (${game.playerCount}/2)`
                        : game.allReady
                        ? "All players ready!"
                        : `${game.readyCount}/${game.playerCount} players ready`}
                    </p>
                  </div>

                  {/* Countdown display */}
                  {game.lobbyCountdown > 0 && (
                    <div className="text-center mb-6">
                      <div
                        className="inline-flex items-center gap-3 px-6 py-3 rounded-2xl border-2"
                        style={{ backgroundColor: "var(--accent-muted)", borderColor: "var(--accent)" }}
                      >
                        <div className="text-3xl font-bold font-mono" style={{ color: "var(--accent)" }}>
                          {game.lobbyCountdown}
                        </div>
                        <div className="text-left">
                          <div className="text-sm font-semibold" style={{ color: "var(--accent)" }}>Starting soon</div>
                          <div className="text-xs" style={{ color: "var(--text-muted)" }}>All players are ready!</div>
                        </div>
                      </div>
                    </div>
                  )}

                  {/* Ready toggle button */}
                  <div className="flex justify-center mb-8">
                    <button
                      onClick={() => game.toggleReady()}
                      disabled={game.lobbyCountdown > 0}
                      className="px-8 py-3 rounded-xl text-sm font-bold cursor-pointer border-2 transition-all disabled:opacity-50 disabled:cursor-not-allowed"
                      style={{
                        backgroundColor: game.readyPlayers[uid] ? "var(--accent)" : "transparent",
                        borderColor: game.readyPlayers[uid] ? "var(--accent)" : "var(--border)",
                        color: game.readyPlayers[uid] ? "var(--bg-primary)" : "var(--text-secondary)",
                        transform: game.readyPlayers[uid] ? "scale(1.02)" : "scale(1)",
                      }}
                    >
                      {game.readyPlayers[uid] ? "✓ Ready!" : "Click to Ready Up"}
                    </button>
                  </div>

                  {/* Players list with ready indicators */}
                  <div
                    className="rounded-xl border overflow-hidden"
                    style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}
                  >
                    <div className="px-4 py-3 border-b flex items-center justify-between" style={{ borderColor: "var(--border)", backgroundColor: "var(--bg-secondary)" }}>
                      <h3 className="text-xs font-semibold uppercase tracking-wider" style={{ color: "var(--text-muted)" }}>
                        Players
                      </h3>
                      <span className="text-xs font-medium" style={{ color: "var(--accent)" }}>
                        {game.readyCount}/{game.playerCount} ready
                      </span>
                    </div>
                    {game.playerCount > 0 ? (
                      <div>
                        {/* Use playerNames as source of truth for all players in room */}
                        {(() => {
                          const allUids = new Set<string>();
                          Object.keys(game.playerNames).forEach(u => allUids.add(u));
                          Object.keys(game.readyPlayers).forEach(u => allUids.add(u));
                          if (uid) allUids.add(uid);

                          return Array.from(allUids).map((playerUid) => {
                            const isReady = !!game.readyPlayers[playerUid];
                            const displayName = playerUid === uid
                              ? "You"
                              : game.playerNames[playerUid] || "Player";

                            return (
                              <div
                                key={playerUid}
                                className="flex items-center justify-between px-4 py-3 border-b last:border-b-0"
                                style={{ borderColor: "var(--border)" }}
                              >
                                <div className="flex items-center gap-3">
                                  <div
                                    className="w-8 h-8 rounded-full flex items-center justify-center text-xs font-bold"
                                    style={{
                                      backgroundColor: isReady ? "var(--accent)" : "var(--bg-hover)",
                                      color: isReady ? "var(--bg-primary)" : "var(--text-muted)",
                                    }}
                                  >
                                    {isReady ? "✓" : "?"}
                                  </div>
                                  <span className="text-sm font-medium" style={{ color: "var(--text-primary)" }}>
                                    {displayName}
                                  </span>
                                </div>
                                <span
                                  className="text-xs px-2 py-0.5 rounded-full font-medium"
                                  style={{
                                    backgroundColor: isReady
                                      ? "rgba(74, 222, 128, 0.15)"
                                      : "rgba(251, 191, 36, 0.15)",
                                    color: isReady ? "#4ade80" : "#fbbf24",
                                  }}
                                >
                                  {isReady ? "Ready" : "Not Ready"}
                                </span>
                              </div>
                            );
                          });
                        })()}
                      </div>
                    ) : (
                      <div className="px-4 py-6 text-center">
                        <p className="text-sm" style={{ color: "var(--text-muted)" }}>Waiting for players...</p>
                      </div>
                    )}
                  </div>

                  {/* Min players hint */}
                  {game.playerCount < 2 && (
                    <p className="text-center text-xs mt-4" style={{ color: "var(--text-muted)" }}>
                      ⏳ Waiting for at least 2 players to enable ready-up
                    </p>
                  )}
                </div>
              )}

              {/* Playing phase — show question if player, standings if spectator */}
              {game.phase === "playing" && game.role === "player" && game.currentQuestion && (
                <QuestionDisplay
                  question={game.currentQuestion}
                  questionStartTime={game.questionStartTime}
                  questionsPerGame={game.questionsPerGame}
                  onAnswer={game.submitAnswer}
                  lastResult={game.lastResult}
                  score={game.score}
                  streak={game.streak}
                />
              )}

              {game.phase === "playing" && game.role === "spectator" && (
                <div className="animate-fade-in">
                  <div className="text-center mb-6">
                    <span className="text-3xl">👁</span>
                    <h2 className="text-lg font-bold mt-2" style={{ color: "var(--text-primary)" }}>Spectating</h2>
                    <p className="text-sm" style={{ color: "var(--text-muted)" }}>Watch the players compete!</p>
                  </div>

                  {/* Live standings */}
                  {game.playerProgress.size > 0 && (
                    <div className="rounded-xl border overflow-hidden" style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}>
                      <div className="px-4 py-3 border-b" style={{ borderColor: "var(--border)", backgroundColor: "var(--bg-secondary)" }}>
                        <h3 className="text-xs font-semibold uppercase tracking-wider" style={{ color: "var(--text-muted)" }}>
                          Live Standings
                        </h3>
                      </div>
                      {Array.from(game.playerProgress.values())
                        .sort((a, b) => b.score - a.score)
                        .map((p, idx) => (
                          <div
                            key={p.uid}
                            className="flex items-center justify-between px-4 py-3 border-b last:border-b-0"
                            style={{ borderColor: "var(--border)" }}
                          >
                            <div className="flex items-center gap-3">
                              <span className="text-sm w-6 text-center" style={{ color: "var(--text-muted)" }}>
                                {idx === 0 ? "🥇" : idx === 1 ? "🥈" : `#${idx + 1}`}
                              </span>
                              <span className="text-sm font-medium" style={{ color: "var(--text-primary)" }}>
                                {p.username || "Player"}
                              </span>
                              {p.finished && <span className="text-xs" style={{ color: "var(--accent)" }}>✓ Done</span>}
                            </div>
                            <div className="flex items-center gap-4">
                              <span className="text-xs" style={{ color: "var(--text-muted)" }}>
                                Q{p.question_index}{game.questionsPerGame > 0 ? `/${game.questionsPerGame}` : ""}
                              </span>
                              <span className="font-bold text-sm" style={{ color: "var(--accent)" }}>{p.score}</span>
                            </div>
                          </div>
                        ))}
                    </div>
                  )}
                </div>
              )}

              {/* Finished phase */}
              {game.phase === "finished" && game.gameOverData && (
                <ScoreBoard
                  scoreboard={game.gameOverData.scoreboard}
                  names={game.gameOverData.names}
                  roomType={game.gameOverData.room_type}
                  currentUid={uid}
                  onPlayAgain={() => {
                    game.reset();
                    fetchRooms();
                  }}
                  onGoHome={() => {
                    game.reset();
                    router.push("/dashboard");
                  }}
                />
              )}

              {/* Player progress for players while playing */}
              {game.phase === "playing" && game.role === "player" && game.playerProgress.size > 0 && (
                <div className="mt-6 p-4 rounded-xl border" style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}>
                  <h3 className="text-xs font-semibold uppercase tracking-wider mb-3" style={{ color: "var(--text-muted)" }}>
                    Players
                  </h3>
                  <div className="space-y-2">
                    {Array.from(game.playerProgress.values()).map((p) => (
                      <div key={p.uid} className="flex items-center justify-between text-sm">
                        <span style={{ color: p.uid === uid ? "var(--accent)" : "var(--text-secondary)" }}>
                          {p.uid === uid ? "You" : (p.username || "Player")}
                          {p.finished && " ✓"}
                        </span>
                        <div className="flex items-center gap-3">
                          <span style={{ color: "var(--text-muted)" }}>
                            Q{p.question_index}{game.questionsPerGame > 0 ? `/${game.questionsPerGame}` : ""}
                          </span>
                          <span className="font-medium" style={{ color: "var(--accent)" }}>{p.score}</span>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>

            {/* Chat sidebar */}
            <div className="lg:col-span-1">
              <ChatPanel
                messages={game.chatMessages}
                onSend={game.sendChat}
                currentUid={uid}
              />
            </div>
          </div>

          {/* Error display */}
          {game.error && (
            <div className="mt-4 p-3 rounded-lg text-sm text-center" style={{ backgroundColor: "rgba(239, 68, 68, 0.15)", color: "var(--danger)" }}>
              {game.error}
            </div>
          )}
        </div>
      </div>
    );
  }

  // ─── Room Browser View ────────────────────────────────────────────────
  return (
    <div className="min-h-screen" style={{ backgroundColor: "var(--bg-primary)" }}>
      <Navbar />
      <div className="max-w-3xl mx-auto px-4 py-8">
        {/* Header */}
        <div className="mb-8">
          <h1 className="text-2xl font-bold mb-1" style={{ color: "var(--text-primary)" }}>
            🏠 Game Rooms
          </h1>
          <p className="text-sm" style={{ color: "var(--text-muted)" }}>
            Create a room, join by code, or browse public rooms
          </p>
        </div>

        {/* ── Action Bar: Create Room + Join by Code ───────────────── */}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 mb-8">
          {/* Create Room button */}
          <button
            onClick={() => setShowCreateModal(true)}
            className="flex items-center gap-3 p-4 rounded-xl border cursor-pointer transition-all hover:scale-[1.01]"
            style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--accent)", borderWidth: "1.5px" }}
          >
            <div className="w-10 h-10 rounded-lg flex items-center justify-center text-xl" style={{ backgroundColor: "var(--accent-muted)" }}>
              ➕
            </div>
            <div className="text-left">
              <div className="text-sm font-semibold" style={{ color: "var(--accent)" }}>Create Room</div>
              <div className="text-xs" style={{ color: "var(--text-muted)" }}>Start a new practice room</div>
            </div>
          </button>

          {/* Join by Code */}
          <div
            className="flex items-center gap-2 p-3 rounded-xl border"
            style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}
          >
            <input
              type="text"
              value={joinCode}
              onChange={(e) => {
                setJoinCode(e.target.value.toUpperCase().slice(0, 5));
                setJoinCodeError("");
              }}
              onKeyDown={(e) => e.key === "Enter" && handleJoinByCode()}
              placeholder="ROOM CODE"
              maxLength={5}
              className="flex-1 px-3 py-2 rounded-lg text-sm font-mono font-bold tracking-widest text-center uppercase border-0 outline-none"
              style={{
                backgroundColor: "var(--bg-hover)",
                color: "var(--text-primary)",
                letterSpacing: "0.25em",
              }}
            />
            <button
              onClick={handleJoinByCode}
              disabled={joinCode.trim().length !== 5}
              className="px-4 py-2 rounded-lg text-sm font-medium cursor-pointer border-0 whitespace-nowrap disabled:opacity-40 disabled:cursor-not-allowed"
              style={{ backgroundColor: "var(--accent)", color: "var(--bg-primary)" }}
            >
              Join
            </button>
          </div>
        </div>

        {/* Join code error */}
        {joinCodeError && (
          <div className="mb-4 p-2 rounded-lg text-xs text-center" style={{ backgroundColor: "rgba(239, 68, 68, 0.15)", color: "var(--danger)" }}>
            {joinCodeError}
          </div>
        )}

        {/* Game error (e.g. room not found) */}
        {game.error && (
          <div className="mb-4 p-2 rounded-lg text-xs text-center" style={{ backgroundColor: "rgba(239, 68, 68, 0.15)", color: "var(--danger)" }}>
            {game.error}
          </div>
        )}

        {/* ── Filters ──────────────────────────────────────────────── */}
        <div className="flex items-center gap-2 mb-6 flex-wrap">
          {[
            { id: "all", label: "All", icon: "🌍" },
            { id: "flag", label: "Flags", icon: "🏳️" },
            { id: "capital", label: "Capitals", icon: "🏛️" },
            { id: "map", label: "Maps", icon: "🗺️" },
          ].map((f) => (
            <button
              key={f.id}
              onClick={() => setFilter(f.id)}
              className="px-3 py-1.5 rounded-lg text-sm cursor-pointer border transition-all"
              style={{
                backgroundColor: filter === f.id ? "var(--accent-muted)" : "var(--bg-card)",
                borderColor: filter === f.id ? "var(--accent)" : "var(--border)",
                color: filter === f.id ? "var(--accent)" : "var(--text-secondary)",
              }}
            >
              {f.icon} {f.label}
            </button>
          ))}
        </div>

        {/* ── Public Rooms List ─────────────────────────────────────── */}
        <h2 className="text-sm font-semibold uppercase tracking-wider mb-4" style={{ color: "var(--text-muted)" }}>
          Public Rooms
        </h2>

        {loading ? (
          <div className="text-center py-16">
            <div className="flex items-center justify-center gap-2 mb-4">
              <div className="w-2 h-2 rounded-full animate-bounce" style={{ backgroundColor: "var(--accent)", animationDelay: "0ms" }} />
              <div className="w-2 h-2 rounded-full animate-bounce" style={{ backgroundColor: "var(--accent)", animationDelay: "150ms" }} />
              <div className="w-2 h-2 rounded-full animate-bounce" style={{ backgroundColor: "var(--accent)", animationDelay: "300ms" }} />
            </div>
            <p className="text-sm" style={{ color: "var(--text-muted)" }}>Loading rooms...</p>
          </div>
        ) : filteredRooms.length === 0 ? (
          <div className="text-center py-16">
            <div className="text-4xl mb-4">🏜️</div>
            <h3 className="text-lg font-semibold mb-1" style={{ color: "var(--text-primary)" }}>No public rooms</h3>
            <p className="text-sm mb-6" style={{ color: "var(--text-muted)" }}>
              Create a room or join a private room by code!
            </p>
          </div>
        ) : (
          <div className="space-y-6">
            {Object.entries(groupedRooms).map(([mode, modeRooms]) => (
              <div key={mode}>
                <h3 className="text-xs font-semibold uppercase tracking-wider mb-3 flex items-center gap-2" style={{ color: "var(--text-muted)" }}>
                  <span>{modeIcons[mode] || "🌍"}</span>
                  {modeLabels[mode] || mode}
                  <span className="text-xs font-normal">({modeRooms.length})</span>
                </h3>
                <div className="space-y-2">
                  {modeRooms.map((room) => {
                    const isInProgress = room.phase === "in_round";
                    const isLobby = room.phase === "lobby" || room.phase === "between_rounds";
                    const canJoinAsPlayer = isLobby && room.player_count < room.max_players;

                    return (
                      <div
                        key={room.room_id}
                        className="flex items-center justify-between p-4 rounded-xl border transition-all"
                        style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}
                      >
                        <div className="flex items-center gap-4">
                          <div
                            className="w-10 h-10 rounded-lg flex items-center justify-center text-xl"
                            style={{ backgroundColor: "var(--accent-muted)" }}
                          >
                            {modeIcons[room.mode_id] || "🌍"}
                          </div>
                          <div>
                            <div className="flex items-center gap-2 mb-0.5">
                              <span className="text-sm font-mono font-bold tracking-wider" style={{ color: "var(--text-primary)" }}>
                                {room.room_code || room.room_id.slice(0, 8)}
                              </span>
                              <span
                                className="text-[10px] px-1.5 py-0.5 rounded-full font-medium uppercase"
                                style={{
                                  backgroundColor: `${phaseColors[room.phase] || "var(--text-muted)"}20`,
                                  color: phaseColors[room.phase] || "var(--text-muted)",
                                }}
                              >
                                {phaseLabels[room.phase] || room.phase}
                              </span>
                            </div>
                            <span className="text-xs" style={{ color: "var(--text-muted)" }}>
                              👥 {room.player_count}/{room.max_players} players
                            </span>
                          </div>
                        </div>
                        <div className="flex gap-2">
                          {canJoinAsPlayer && (
                            <button
                              onClick={() => handleJoinRoom(room.room_id)}
                              className="px-4 py-2 rounded-lg text-xs font-medium cursor-pointer border-0"
                              style={{ backgroundColor: "var(--accent)", color: "var(--bg-primary)" }}
                            >
                              Join
                            </button>
                          )}
                          {isInProgress && (
                            <button
                              onClick={() => handleJoinRoom(room.room_id)}
                              className="px-4 py-2 rounded-lg text-xs font-medium cursor-pointer border"
                              style={{ backgroundColor: "transparent", borderColor: "var(--info)", color: "var(--info)" }}
                            >
                              👁 Spectate
                            </button>
                          )}
                          {!canJoinAsPlayer && !isInProgress && (
                            <span className="px-3 py-2 text-xs" style={{ color: "var(--text-muted)" }}>
                              Full
                            </span>
                          )}
                        </div>
                      </div>
                    );
                  })}
                </div>
              </div>
            ))}
          </div>
        )}

        {/* Refresh hint */}
        {!loading && (
          <p className="text-center text-xs mt-8" style={{ color: "var(--text-muted)" }}>
            Auto-refreshes every 5 seconds • {rooms.length} public room{rooms.length !== 1 ? "s" : ""}
          </p>
        )}
      </div>

      {/* ── Create Room Modal ──────────────────────────────────────── */}
      {showCreateModal && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center p-4"
          style={{ backgroundColor: "rgba(0,0,0,0.6)" }}
          onClick={() => setShowCreateModal(false)}
        >
          <div
            className="w-full max-w-md rounded-2xl border p-6"
            style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}
            onClick={(e) => e.stopPropagation()}
          >
            <h2 className="text-lg font-bold mb-1" style={{ color: "var(--text-primary)" }}>
              Create a Room
            </h2>
            <p className="text-xs mb-6" style={{ color: "var(--text-muted)" }}>
              Only practice modes — competitive matches use matchmaking
            </p>

            {/* Mode selector */}
            <label className="text-xs font-semibold uppercase tracking-wider block mb-2" style={{ color: "var(--text-muted)" }}>
              Game Mode
            </label>
            <div className="grid grid-cols-3 gap-2 mb-6">
              {[
                { id: "flag", icon: "🏳️", label: "Flags" },
                { id: "capital", icon: "🏛️", label: "Capitals" },
                { id: "map", icon: "🗺️", label: "Maps" },
              ].map((m) => (
                <button
                  key={m.id}
                  onClick={() => setCreateMode(m.id)}
                  className="flex flex-col items-center gap-1 p-3 rounded-xl border cursor-pointer transition-all"
                  style={{
                    backgroundColor: createMode === m.id ? "var(--accent-muted)" : "var(--bg-hover)",
                    borderColor: createMode === m.id ? "var(--accent)" : "var(--border)",
                    borderWidth: createMode === m.id ? "2px" : "1px",
                  }}
                >
                  <span className="text-2xl">{m.icon}</span>
                  <span
                    className="text-xs font-medium"
                    style={{ color: createMode === m.id ? "var(--accent)" : "var(--text-secondary)" }}
                  >
                    {m.label}
                  </span>
                </button>
              ))}
            </div>

            {/* Public/Private toggle */}
            <label className="text-xs font-semibold uppercase tracking-wider block mb-2" style={{ color: "var(--text-muted)" }}>
              Room Visibility
            </label>
            <div className="grid grid-cols-2 gap-2 mb-6">
              <button
                onClick={() => setCreateIsPublic(true)}
                className="flex items-center justify-center gap-2 p-3 rounded-xl border cursor-pointer transition-all"
                style={{
                  backgroundColor: createIsPublic ? "var(--accent-muted)" : "var(--bg-hover)",
                  borderColor: createIsPublic ? "var(--accent)" : "var(--border)",
                  borderWidth: createIsPublic ? "2px" : "1px",
                }}
              >
                <span>🌐</span>
                <span className="text-sm font-medium" style={{ color: createIsPublic ? "var(--accent)" : "var(--text-secondary)" }}>
                  Public
                </span>
              </button>
              <button
                onClick={() => setCreateIsPublic(false)}
                className="flex items-center justify-center gap-2 p-3 rounded-xl border cursor-pointer transition-all"
                style={{
                  backgroundColor: !createIsPublic ? "var(--accent-muted)" : "var(--bg-hover)",
                  borderColor: !createIsPublic ? "var(--accent)" : "var(--border)",
                  borderWidth: !createIsPublic ? "2px" : "1px",
                }}
              >
                <span>🔒</span>
                <span className="text-sm font-medium" style={{ color: !createIsPublic ? "var(--accent)" : "var(--text-secondary)" }}>
                  Private
                </span>
              </button>
            </div>

            <p className="text-xs mb-6" style={{ color: "var(--text-muted)" }}>
              {createIsPublic
                ? "Anyone can find and join your room from the browse page."
                : "Only people with the room code can join."}
            </p>

            {/* Actions */}
            <div className="flex gap-3">
              <button
                onClick={() => setShowCreateModal(false)}
                className="flex-1 px-4 py-2.5 rounded-lg text-sm cursor-pointer border"
                style={{ backgroundColor: "transparent", borderColor: "var(--border)", color: "var(--text-secondary)" }}
              >
                Cancel
              </button>
              <button
                onClick={handleCreateRoom}
                className="flex-1 px-4 py-2.5 rounded-lg text-sm font-medium cursor-pointer border-0"
                style={{ backgroundColor: "var(--accent)", color: "var(--bg-primary)" }}
              >
                Create Room
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
