"use client";

import { useSearchParams, useRouter } from "next/navigation";
import { useEffect, useRef, Suspense } from "react";
import { useAuth } from "@/context/AuthContext";
import { useGame } from "@/hooks/useGame";
import Navbar from "@/components/Navbar";
import QuestionDisplay from "@/components/QuestionDisplay";

function PlayContent() {
  const searchParams = useSearchParams();
  const mode = searchParams.get("mode") || "flag";
  const router = useRouter();
  const { isLoggedIn } = useAuth();

  const game = useGame();
  const quittingRef = useRef(false);

  useEffect(() => {
    if (!isLoggedIn) router.push("/");
  }, [isLoggedIn, router]);

  // Auto-start solo practice when page loads
  useEffect(() => {
    if (isLoggedIn && game.phase === "idle" && game.connected && !quittingRef.current) {
      game.startPractice(mode);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [isLoggedIn, game.phase, game.connected, mode]);

  // Handle browser back button during practice — treat as "Quit Practice"
  useEffect(() => {
    if (game.phase !== "playing" && game.phase !== "queuing" && game.phase !== "lobby") return;

    window.history.pushState(null, "", window.location.href);

    const handlePopState = () => {
      quittingRef.current = true;
      game.leaveRoom();
      router.push("/dashboard");
    };

    window.addEventListener("popstate", handlePopState);
    return () => {
      window.removeEventListener("popstate", handlePopState);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [game.phase]);

  const modeLabels: Record<string, string> = {
    flag: "🏳️ Flag Mode",
    capital: "🏛️ Capital Mode",
    map: "🗺️ Map Mode",
  };

  const handleQuit = () => {
    quittingRef.current = true;
    game.leaveRoom();
    router.push("/dashboard");
  };

  return (
    <div className="min-h-screen" style={{ backgroundColor: "var(--bg-primary)" }}>
      <Navbar />
      <div className="max-w-2xl mx-auto px-4 py-8">

        {/* Loading / starting */}
        {(game.phase === "idle" || game.phase === "queuing" || game.phase === "lobby") && (
          <div className="text-center py-20 animate-fade-in">
            <div className="text-5xl mb-6 animate-pulse-glow inline-block p-6 rounded-full" style={{ backgroundColor: "var(--bg-card)" }}>
              {mode === "flag" ? "🏳️" : mode === "capital" ? "🏛️" : "🗺️"}
            </div>
            <h2 className="text-xl font-bold mb-2" style={{ color: "var(--text-primary)" }}>
              {modeLabels[mode] || mode}
            </h2>
            <p className="text-sm mb-6" style={{ color: "var(--text-muted)" }}>
              Starting practice...
            </p>
            <div className="flex items-center justify-center gap-2 mb-8">
              <div className="w-2 h-2 rounded-full animate-bounce" style={{ backgroundColor: "var(--accent)", animationDelay: "0ms" }} />
              <div className="w-2 h-2 rounded-full animate-bounce" style={{ backgroundColor: "var(--accent)", animationDelay: "150ms" }} />
              <div className="w-2 h-2 rounded-full animate-bounce" style={{ backgroundColor: "var(--accent)", animationDelay: "300ms" }} />
            </div>
            <button
              onClick={handleQuit}
              className="px-6 py-2 rounded-lg text-sm cursor-pointer border"
              style={{ backgroundColor: "transparent", borderColor: "var(--border)", color: "var(--text-secondary)" }}
            >
              Cancel
            </button>
          </div>
        )}

        {/* Playing — solo practice, no chat sidebar */}
        {game.phase === "playing" && game.currentQuestion && (
          <div>
            {/* Quit button */}
            <div className="flex justify-between items-center mb-4">
              <h2 className="text-sm font-semibold" style={{ color: "var(--text-muted)" }}>
                {modeLabels[mode] || mode} — Solo Practice
              </h2>
              <button
                onClick={handleQuit}
                className="px-4 py-1.5 rounded-lg text-xs cursor-pointer border transition-all hover:opacity-80"
                style={{ backgroundColor: "rgba(239, 68, 68, 0.1)", borderColor: "var(--danger)", color: "var(--danger)" }}
              >
                ✕ Quit Practice
              </button>
            </div>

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
        )}

        {/* Finished — safety net: if GAME_OVER fires in practice, show summary */}
        {game.phase === "finished" && (
          <div className="text-center py-16 animate-fade-in">
            <div className="text-5xl mb-4">🎯</div>
            <h2 className="text-2xl font-bold mb-2" style={{ color: "var(--text-primary)" }}>
              Practice Complete
            </h2>
            <p className="text-sm mb-6" style={{ color: "var(--text-muted)" }}>
              Great session! You scored <span className="font-bold" style={{ color: "var(--accent)" }}>{game.gameOverData?.scoreboard?.[0]?.score ?? game.score}</span> points.
            </p>
            <div className="flex gap-3 justify-center">
              <button
                onClick={() => {
                  quittingRef.current = false;
                  game.reset();
                }}
                className="px-6 py-3 rounded-xl font-medium text-sm cursor-pointer border-0"
                style={{ backgroundColor: "var(--accent)", color: "var(--bg-primary)" }}
              >
                Play Again
              </button>
              <button
                onClick={() => {
                  quittingRef.current = true;
                  router.push("/dashboard");
                }}
                className="px-6 py-3 rounded-xl font-medium text-sm cursor-pointer border"
                style={{ backgroundColor: "transparent", borderColor: "var(--border)", color: "var(--text-secondary)" }}
              >
                Back to Home
              </button>
            </div>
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
