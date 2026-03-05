"use client";

import { useState, useEffect } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/context/AuthContext";
import { auth } from "@/lib/firebase";
import Navbar from "@/components/Navbar";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080";

interface MatchRecord {
  room_id: string;
  player1_uid: string;
  player2_uid: string;
  player1_score: number;
  player2_score: number;
  player1_rating_before: number;
  player1_rating_after: number;
  player2_rating_before: number;
  player2_rating_after: number;
  winner_uid: string;
  finished_at: string;
}

export default function ProfilePage() {
  const { user, uid, isLoggedIn, refreshProfile } = useAuth();
  const router = useRouter();
  const [matches, setMatches] = useState<MatchRecord[]>([]);
  const [matchNames, setMatchNames] = useState<Record<string, string>>({});
  const [loadingMatches, setLoadingMatches] = useState(true);

  useEffect(() => {
    if (!isLoggedIn) {
      router.push("/");
      return;
    }
    refreshProfile();
    fetchMatches();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [isLoggedIn, router]);

  async function fetchMatches() {
    try {
      const headers: Record<string, string> = {};
      if (auth.currentUser) {
        try { headers["Authorization"] = `Bearer ${await auth.currentUser.getIdToken()}`; } catch {}
      }
      const res = await fetch(`${API_BASE}/api/history?uid=${uid}`, { headers });
      if (res.ok) {
        const data = await res.json();
        setMatches(data.matches || []);
        setMatchNames(data.names || {});
      }
    } catch (err) {
      console.error("Failed to fetch match history:", err);
    } finally {
      setLoadingMatches(false);
    }
  }

  if (!isLoggedIn || !user) return null;

  const winRate = user.comp_wins + user.comp_losses > 0
    ? Math.round((user.comp_wins / (user.comp_wins + user.comp_losses)) * 100)
    : 0;

  const totalGames = user.comp_wins + user.comp_losses + user.comp_draws;

  return (
    <div className="min-h-screen" style={{ backgroundColor: "var(--bg-primary)" }}>
      <Navbar />
      <div className="max-w-2xl mx-auto px-4 py-8">

        {/* Profile header */}
        <div className="p-6 rounded-2xl border mb-8" style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}>
          <div className="flex items-center gap-4 mb-6">
            <div className="w-16 h-16 rounded-full flex items-center justify-center text-2xl" style={{ backgroundColor: "var(--accent-muted)" }}>
              🌍
            </div>
            <div>
              <h1 className="text-xl font-bold" style={{ color: "var(--text-primary)" }}>
                {user.username}
              </h1>
              <p className="text-sm" style={{ color: "var(--text-muted)" }}>
                GeoNerds Player
              </p>
            </div>
            <div className="ml-auto text-right">
              <div className="text-2xl font-bold" style={{ color: "var(--gold)" }}>
                ⭐ {user.rating}
              </div>
              <p className="text-xs" style={{ color: "var(--text-muted)" }}>ELO Rating</p>
            </div>
          </div>

          {/* Stats grid */}
          <div className="grid grid-cols-5 gap-3">
            {[
              { label: "Games", value: totalGames, color: "var(--text-primary)" },
              { label: "Wins", value: user.comp_wins, color: "var(--accent)" },
              { label: "Losses", value: user.comp_losses, color: "var(--danger)" },
              { label: "Draws", value: user.comp_draws, color: "var(--warning)" },
              { label: "Win Rate", value: `${winRate}%`, color: "var(--info)" },
            ].map((s) => (
              <div key={s.label} className="text-center p-3 rounded-xl" style={{ backgroundColor: "var(--bg-hover)" }}>
                <div className="text-lg font-bold" style={{ color: s.color }}>{s.value}</div>
                <div className="text-xs" style={{ color: "var(--text-muted)" }}>{s.label}</div>
              </div>
            ))}
          </div>
        </div>

        {/* Best streaks */}
        {user.best_streaks && Object.keys(user.best_streaks).length > 0 && (
          <div className="p-5 rounded-xl border mb-8" style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}>
            <h2 className="text-sm font-semibold uppercase tracking-wider mb-4" style={{ color: "var(--text-muted)" }}>
              🔥 Best Streaks
            </h2>
            <div className="grid grid-cols-3 gap-3">
              {Object.entries(user.best_streaks).map(([mode, streak]) => {
                const icon = mode === "flag" ? "🏳️" : mode === "capital" ? "🏛️" : "🗺️";
                return (
                  <div key={mode} className="flex items-center gap-2 p-3 rounded-lg" style={{ backgroundColor: "var(--bg-hover)" }}>
                    <span>{icon}</span>
                    <div>
                      <div className="text-sm font-medium capitalize" style={{ color: "var(--text-primary)" }}>{mode}</div>
                      <div className="text-xs" style={{ color: "var(--gold)" }}>{streak} streak</div>
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        )}

        {/* Practice score */}
        <div className="p-5 rounded-xl border mb-8" style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}>
          <div className="flex items-center justify-between">
            <div>
              <h2 className="text-sm font-semibold uppercase tracking-wider" style={{ color: "var(--text-muted)" }}>
                📊 Total Practice Score
              </h2>
            </div>
            <span className="text-2xl font-bold" style={{ color: "var(--accent)" }}>
              {user.practice_score}
            </span>
          </div>
        </div>

        {/* Match history */}
        <div>
          <h2 className="text-sm font-semibold uppercase tracking-wider mb-4" style={{ color: "var(--text-muted)" }}>
            📋 Recent Competitive Matches
          </h2>

          {loadingMatches ? (
            <p className="text-sm py-8 text-center" style={{ color: "var(--text-muted)" }}>Loading...</p>
          ) : matches.length === 0 ? (
            <div className="text-center py-10 rounded-xl border" style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}>
              <div className="text-3xl mb-2">🏟️</div>
              <p className="text-sm" style={{ color: "var(--text-muted)" }}>No competitive matches yet.</p>
            </div>
          ) : (
            <div className="space-y-2">
              {matches.map((m) => {
                const isPlayer1 = m.player1_uid === uid;
                const myScore = isPlayer1 ? m.player1_score : m.player2_score;
                const oppScore = isPlayer1 ? m.player2_score : m.player1_score;
                const myRatingBefore = isPlayer1 ? m.player1_rating_before : m.player2_rating_before;
                const myRatingAfter = isPlayer1 ? m.player1_rating_after : m.player2_rating_after;
                const ratingChange = myRatingAfter - myRatingBefore;
                const won = m.winner_uid === uid;
                const draw = m.winner_uid === "";
                const opponent = isPlayer1 ? m.player2_uid : m.player1_uid;

                return (
                  <div key={m.room_id} className="flex items-center justify-between p-4 rounded-xl border" style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}>
                    <div className="flex items-center gap-3">
                      <span className="text-lg">
                        {draw ? "🤝" : won ? "✅" : "❌"}
                      </span>
                      <div>
                        <span className="text-sm font-medium" style={{ color: "var(--text-primary)" }}>
                          vs {matchNames[opponent] || "Player"}
                        </span>
                        <div className="text-xs" style={{ color: "var(--text-muted)" }}>
                          {myScore} — {oppScore}
                        </div>
                      </div>
                    </div>
                    <div className="text-right">
                      <span className="text-sm font-bold" style={{ color: ratingChange >= 0 ? "var(--accent)" : "var(--danger)" }}>
                        {ratingChange >= 0 ? "+" : ""}{ratingChange}
                      </span>
                      <div className="text-xs" style={{ color: "var(--text-muted)" }}>
                        {myRatingBefore} → {myRatingAfter}
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
