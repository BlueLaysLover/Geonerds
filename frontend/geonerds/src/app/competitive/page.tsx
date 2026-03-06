"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { useAuth } from "@/context/AuthContext";
import { useWebSocket } from "@/context/WebSocketContext";
import { useGame } from "@/hooks/useGame";
import Navbar from "@/components/Navbar";
import QuestionDisplay from "@/components/QuestionDisplay";
import ScoreBoard from "@/components/ScoreBoard";
import ChatPanel from "@/components/ChatPanel";

export default function CompetitivePage() {
  const router = useRouter();
  const { uid, user, isLoggedIn } = useAuth();
  const { unlockCompetitive } = useWebSocket();
  const game = useGame();

  useEffect(() => {
    if (!isLoggedIn) router.push("/");
  }, [isLoggedIn, router]);

  // Block browser back button during active competitive game
  // (queuing, lobby, playing phases — not idle or finished)
  const isActiveGame = game.phase === "queuing" || game.phase === "lobby" || game.phase === "playing";

  useEffect(() => {
    if (!isActiveGame) return;

    // Push a dummy history entry so pressing back doesn't leave the page
    window.history.pushState(null, "", window.location.href);

    const handlePopState = () => {
      // Re-push to prevent leaving
      window.history.pushState(null, "", window.location.href);
    };

    window.addEventListener("popstate", handlePopState);
    return () => {
      window.removeEventListener("popstate", handlePopState);
    };
  }, [isActiveGame]);

  // Also block beforeunload (tab close / refresh warning) during active game
  useEffect(() => {
    if (!isActiveGame) return;

    const handleBeforeUnload = (e: BeforeUnloadEvent) => {
      e.preventDefault();
    };

    window.addEventListener("beforeunload", handleBeforeUnload);
    return () => {
      window.removeEventListener("beforeunload", handleBeforeUnload);
    };
  }, [isActiveGame]);

  // Auto-join competitive queue
  useEffect(() => {
    if (!isLoggedIn || !game.connected || game.phase !== "idle") return;
    // Don't auto-queue if user just intentionally cancelled
    if (game.cancelledRef.current) return;
    game.joinCompetitiveQueue();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [isLoggedIn, game.phase, game.connected]);

  return (
    <div className="min-h-screen" style={{ backgroundColor: "var(--bg-primary)" }}>
      <Navbar />
      <div className="max-w-4xl mx-auto px-4 py-8">

        {/* Queuing */}
        {(game.phase === "idle" || game.phase === "queuing") && (
          <div className="text-center py-20 animate-fade-in max-w-2xl mx-auto">
            <div className="text-5xl mb-6 animate-pulse-glow inline-block p-6 rounded-full" style={{ backgroundColor: "var(--bg-card)" }}>
              ⚔️
            </div>
            <h2 className="text-xl font-bold mb-2" style={{ color: "var(--text-primary)" }}>
              Competitive 1v1
            </h2>
            <p className="text-sm mb-2" style={{ color: "var(--text-muted)" }}>
              {game.phase === "queuing" ? "Finding an opponent..." : "Connecting..."}
            </p>
            {user && (
              <p className="text-sm mb-6" style={{ color: "var(--gold)" }}>
                Your Rating: ⭐ {user.rating}
              </p>
            )}
            <div className="flex items-center justify-center gap-2 mb-8">
              <div className="w-2 h-2 rounded-full animate-bounce" style={{ backgroundColor: "var(--gold)", animationDelay: "0ms" }} />
              <div className="w-2 h-2 rounded-full animate-bounce" style={{ backgroundColor: "var(--gold)", animationDelay: "150ms" }} />
              <div className="w-2 h-2 rounded-full animate-bounce" style={{ backgroundColor: "var(--gold)", animationDelay: "300ms" }} />
            </div>
            <button
              onClick={() => {
                // Prevent CompetitiveGuard from immediately bouncing back to /competitive
                // while the server processes the leave_matchmaking request.
                unlockCompetitive();
                game.leaveQueue();
                router.push("/dashboard");
              }}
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
            <div className="text-4xl mb-4">⚔️</div>
            <h2 className="text-xl font-bold mb-2" style={{ color: "var(--gold)" }}>Opponent Found!</h2>
            <p className="text-sm mb-2" style={{ color: "var(--text-muted)" }}>
              Ranked 1v1 : Mixed Modes
            </p>
            <p className="text-sm" style={{ color: "var(--accent)" }}>
              Match starting in 3 seconds...
            </p>
          </div>
        )}

        {/* Playing */}
        {game.phase === "playing" && game.currentQuestion && (
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
            <div className="lg:col-span-2">
              {/* Opponent progress bar */}
              {game.playerProgress.size > 0 && (
                <div className="mb-6 p-3 rounded-xl border flex items-center justify-between" style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}>
                  {Array.from(game.playerProgress.values()).map((p) => (
                    <div key={p.uid} className="flex items-center gap-2">
                      <span className="text-xs" style={{ color: p.uid === uid ? "var(--accent)" : "var(--text-secondary)" }}>
                        {p.uid === uid ? "You" : (p.username || "Opponent")}
                      </span>
                      <div className="w-24 h-1.5 rounded-full" style={{ backgroundColor: "var(--bg-primary)" }}>
                        <div
                          className="h-full rounded-full transition-all"
                          style={{
                            width: game.questionsPerGame > 0 ? `${(p.question_index / game.questionsPerGame) * 100}%` : "50%",
                            backgroundColor: p.uid === uid ? "var(--accent)" : "var(--warning)",
                          }}
                        />
                      </div>
                      <span className="text-xs font-bold" style={{ color: "var(--accent)" }}>
                        {p.score}
                      </span>
                    </div>
                  ))}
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

        {/* Finished */}
        {game.phase === "finished" && game.gameOverData && (
          <div className="max-w-2xl mx-auto">
            <ScoreBoard
              scoreboard={game.gameOverData.scoreboard}
              elo={game.gameOverData.elo}
              names={game.gameOverData.names}
              roomType="competitive"
              currentUid={uid}
              disconnect={game.gameOverData.disconnect}
              disconnectedUid={game.gameOverData.disconnected_uid}
              onPlayAgain={() => {
                game.reset();
                game.joinCompetitiveQueue();
              }}
              onGoHome={() => { game.reset(); router.push("/dashboard"); }}
            />
          </div>
        )}

        {/* Error */}
        {game.error && (
          <div className="mt-4 p-3 rounded-lg text-sm text-center" style={{ backgroundColor: "rgba(239, 68, 68, 0.15)", color: "var(--danger)" }}>
            {game.error}
          </div>
        )}
      </div>
    </div>
  );
}
