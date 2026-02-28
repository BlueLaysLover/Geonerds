"use client";

import { useSearchParams, useRouter } from "next/navigation";
import { useEffect, Suspense } from "react";
import { useAuth } from "@/context/AuthContext";
import { useGame } from "@/hooks/useGame";
import Navbar from "@/components/Navbar";
import QuestionDisplay from "@/components/QuestionDisplay";
import ScoreBoard from "@/components/ScoreBoard";
import ChatPanel from "@/components/ChatPanel";

function PlayContent() {
  const searchParams = useSearchParams();
  const mode = searchParams.get("mode") || "flag";
  const router = useRouter();
  const { uid, isLoggedIn } = useAuth();

  const game = useGame();

  useEffect(() => {
    if (!isLoggedIn) router.push("/");
  }, [isLoggedIn, router]);

  // Auto-join queue when page loads
  useEffect(() => {
    if (isLoggedIn && game.phase === "idle" && game.connected) {
      game.joinPracticeQueue(mode);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [isLoggedIn, game.phase, game.connected, mode]);

  const modeLabels: Record<string, string> = {
    flag: "🏳️ Flag Mode",
    capital: "🏛️ Capital Mode",
    map: "🗺️ Map Mode",
  };

  const isInfinite = game.questionsPerGame === 0;

  return (
    <div className="min-h-screen" style={{ backgroundColor: "var(--bg-primary)" }}>
      <Navbar />
      <div className="max-w-4xl mx-auto px-4 py-8">

        {/* Queuing */}
        {(game.phase === "idle" || game.phase === "queuing") && (
          <div className="text-center py-20 animate-fade-in max-w-2xl mx-auto">
            <div className="text-5xl mb-6 animate-pulse-glow inline-block p-6 rounded-full" style={{ backgroundColor: "var(--bg-card)" }}>
              {mode === "flag" ? "🏳️" : mode === "capital" ? "🏛️" : "🗺️"}
            </div>
            <h2 className="text-xl font-bold mb-2" style={{ color: "var(--text-primary)" }}>
              {modeLabels[mode] || mode}
            </h2>
            <p className="text-sm mb-6" style={{ color: "var(--text-muted)" }}>
              {game.phase === "queuing" ? "Searching for players..." : "Connecting..."}
            </p>
            <div className="flex items-center justify-center gap-2 mb-8">
              <div className="w-2 h-2 rounded-full animate-bounce" style={{ backgroundColor: "var(--accent)", animationDelay: "0ms" }} />
              <div className="w-2 h-2 rounded-full animate-bounce" style={{ backgroundColor: "var(--accent)", animationDelay: "150ms" }} />
              <div className="w-2 h-2 rounded-full animate-bounce" style={{ backgroundColor: "var(--accent)", animationDelay: "300ms" }} />
            </div>
            <button
              onClick={() => { game.leaveQueue(); router.push("/dashboard"); }}
              className="px-6 py-2 rounded-lg text-sm cursor-pointer border"
              style={{ backgroundColor: "transparent", borderColor: "var(--border)", color: "var(--text-secondary)" }}
            >
              Cancel
            </button>
          </div>
        )}

        {/* Lobby */}
        {game.phase === "lobby" && (
          <div className="text-center py-20 animate-fade-in max-w-2xl mx-auto">
            <div className="text-4xl mb-4">🎮</div>
            <h2 className="text-xl font-bold mb-2" style={{ color: "var(--text-primary)" }}>Match Found!</h2>
            <p className="text-sm mb-2" style={{ color: "var(--text-muted)" }}>
              Room: {game.roomId.slice(0, 8)}...
            </p>
            <p className="text-sm" style={{ color: "var(--accent)" }}>
              Game starting soon...
            </p>
          </div>
        )}

        {/* Playing */}
        {game.phase === "playing" && game.currentQuestion && (
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
            <div className="lg:col-span-2">
              {/* Quit button for infinite practice */}
              {isInfinite && (
                <div className="flex justify-end mb-4">
                  <button
                    onClick={() => { game.leaveRoom(); router.push("/dashboard"); }}
                    className="px-4 py-1.5 rounded-lg text-xs cursor-pointer border"
                    style={{ backgroundColor: "transparent", borderColor: "var(--border)", color: "var(--text-muted)" }}
                  >
                    ✕ Quit Practice
                  </button>
                </div>
              )}

              <QuestionDisplay
                question={game.currentQuestion}
                questionStartTime={game.questionStartTime}
                questionsPerGame={game.questionsPerGame}
                onAnswer={game.submitAnswer}
                lastResult={game.lastResult}
                score={game.score}
                streak={game.streak}
              />

              {/* Player progress */}
              {game.playerProgress.size > 0 && (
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
                            Q{p.question_index}{isInfinite ? "" : `/${game.questionsPerGame}`}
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
        )}

        {/* Finished — only for non-infinite mode */}
        {game.phase === "finished" && game.gameOverData && (
          <div className="max-w-2xl mx-auto">
            <ScoreBoard
              scoreboard={game.gameOverData.scoreboard}
              names={game.gameOverData.names}
              roomType={game.gameOverData.room_type}
              currentUid={uid}
              onPlayAgain={() => {
                game.reset();
                game.joinPracticeQueue(mode);
              }}
              onGoHome={() => { game.reset(); router.push("/dashboard"); }}
            />
          </div>
        )}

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

export default function PlayPage() {
  return (
    <Suspense fallback={<div className="min-h-screen flex items-center justify-center" style={{ backgroundColor: "var(--bg-primary)", color: "var(--text-muted)" }}>Loading...</div>}>
      <PlayContent />
    </Suspense>
  );
}
