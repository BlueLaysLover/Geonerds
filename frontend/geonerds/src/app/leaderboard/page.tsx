"use client";

import { useState, useEffect } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/context/AuthContext";
import Navbar from "@/components/Navbar";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080";

interface LeaderboardRow {
  rank: number;
  uid: string;
  username: string;
  rating: number;
}

export default function LeaderboardPage() {
  const { uid, isLoggedIn } = useAuth();
  const router = useRouter();
  const [rows, setRows] = useState<LeaderboardRow[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!isLoggedIn) {
      router.push("/");
      return;
    }
    fetchLeaderboard();
  }, [isLoggedIn, router]);

  async function fetchLeaderboard() {
    try {
      const res = await fetch(`${API_BASE}/api/leaderboard?limit=50`);
      if (res.ok) {
        const data = await res.json();
        setRows(data.leaderboard || []);
      }
    } catch (err) {
      console.error("Failed to fetch leaderboard:", err);
    } finally {
      setLoading(false);
    }
  }

  const getMedal = (rank: number) => {
    if (rank === 1) return "🥇";
    if (rank === 2) return "🥈";
    if (rank === 3) return "🥉";
    return `#${rank}`;
  };

  const getRankColor = (rank: number) => {
    if (rank === 1) return "var(--gold)";
    if (rank === 2) return "var(--silver)";
    if (rank === 3) return "var(--bronze)";
    return "var(--text-muted)";
  };

  return (
    <div className="min-h-screen" style={{ backgroundColor: "var(--bg-primary)" }}>
      <Navbar />
      <div className="max-w-2xl mx-auto px-4 py-8">
        <div className="mb-8">
          <h1 className="text-2xl font-bold mb-1" style={{ color: "var(--text-primary)" }}>
            🏆 Leaderboard
          </h1>
          <p className="text-sm" style={{ color: "var(--text-muted)" }}>
            Top players by competitive ELO rating
          </p>
        </div>

        {loading ? (
          <div className="text-center py-16">
            <p style={{ color: "var(--text-muted)" }}>Loading leaderboard...</p>
          </div>
        ) : rows.length === 0 ? (
          <div className="text-center py-16 rounded-xl border" style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}>
            <div className="text-4xl mb-4">🏜️</div>
            <p style={{ color: "var(--text-muted)" }}>No ranked players yet. Be the first!</p>
          </div>
        ) : (
          <div className="rounded-xl border overflow-hidden" style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}>
            {/* Header */}
            <div className="flex items-center px-5 py-3 border-b text-xs font-semibold uppercase tracking-wider" style={{ borderColor: "var(--border)", color: "var(--text-muted)" }}>
              <span className="w-16">Rank</span>
              <span className="flex-1">Player</span>
              <span className="w-20 text-right">Rating</span>
            </div>

            {/* Rows */}
            {rows.map((row) => {
              const isMe = row.uid === uid;
              return (
                <div
                  key={row.uid}
                  className="flex items-center px-5 py-4 border-b last:border-b-0 transition-colors"
                  style={{
                    borderColor: "var(--border)",
                    backgroundColor: isMe ? "var(--accent-muted)" : "transparent",
                  }}
                >
                  <span className="w-16 text-lg font-medium" style={{ color: getRankColor(row.rank) }}>
                    {getMedal(row.rank)}
                  </span>
                  <div className="flex-1">
                    <span className="font-medium text-sm" style={{ color: isMe ? "var(--accent)" : "var(--text-primary)" }}>
                      {row.username}
                    </span>
                    {isMe && (
                      <span className="ml-2 text-xs px-1.5 py-0.5 rounded" style={{ backgroundColor: "var(--accent-muted)", color: "var(--accent)" }}>
                        You
                      </span>
                    )}
                  </div>
                  <span className="w-20 text-right font-bold" style={{ color: "var(--gold)" }}>
                    {row.rating}
                  </span>
                </div>
              );
            })}
          </div>
        )}

        {/* Refresh */}
        <div className="mt-6 text-center">
          <button
            onClick={fetchLeaderboard}
            className="px-4 py-2 rounded-lg text-sm cursor-pointer border"
            style={{ backgroundColor: "transparent", borderColor: "var(--border)", color: "var(--text-secondary)" }}
          >
            Refresh
          </button>
        </div>
      </div>
    </div>
  );
}
