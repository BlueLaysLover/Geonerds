"use client";

import { useRouter } from "next/navigation";
import { useAuth } from "@/context/AuthContext";
import Navbar from "@/components/Navbar";
import GameModeCard from "@/components/GameModeCard";
import { useEffect } from "react";

export default function DashboardPage() {
  const { user, isLoggedIn } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!isLoggedIn) router.push("/");
  }, [isLoggedIn, router]);

  if (!isLoggedIn || !user) return null;

  const stats = [
    { label: "Rating", value: user.rating, icon: "⭐" },
    { label: "Wins", value: user.comp_wins, icon: "✅" },
    { label: "Losses", value: user.comp_losses, icon: "❌" },
    { label: "Practice Score", value: user.practice_score, icon: "📊" },
  ];

  return (
    <div className="min-h-screen" style={{ backgroundColor: "var(--bg-primary)" }}>
      <Navbar />

      <div className="max-w-3xl mx-auto px-4 py-8">
        {/* Welcome */}
        <div className="mb-8">
          <h1 className="text-2xl font-bold mb-1" style={{ color: "var(--text-primary)" }}>
            Welcome back, <span style={{ color: "var(--accent)" }}>{user.username}</span>
          </h1>
          <p className="text-sm" style={{ color: "var(--text-muted)" }}>
            Choose a game mode to get started
          </p>
        </div>

        {/* Quick stats */}
        <div className="grid grid-cols-4 gap-3 mb-10">
          {stats.map((s) => (
            <div key={s.label} className="p-4 rounded-xl border text-center" style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}>
              <div className="text-xl mb-1">{s.icon}</div>
              <div className="text-lg font-bold" style={{ color: "var(--text-primary)" }}>{s.value}</div>
              <div className="text-xs" style={{ color: "var(--text-muted)" }}>{s.label}</div>
            </div>
          ))}
        </div>

        {/* Competitive */}
        <div className="mb-8">
          <h2 className="text-sm font-semibold uppercase tracking-wider mb-4" style={{ color: "var(--text-muted)" }}>
            Competitive
          </h2>
          <GameModeCard
            icon="⚔️"
            title="Competitive 1v1"
            description="Rated match with mixed question types. Win to gain ELO rating!"
            tag="Ranked"
            tagColor="gold"
            onClick={() => router.push("/competitive")}
          />
        </div>

        {/* Rooms */}
        <div className="mb-8">
          <h2 className="text-sm font-semibold uppercase tracking-wider mb-4" style={{ color: "var(--text-muted)" }}>
            Rooms
          </h2>
          <div className="space-y-3">
            <GameModeCard
              icon="🏠"
              title="Create or Join a Room"
              description="Create a practice room, browse public rooms, or join a private room by code."
              tag="Live"
              onClick={() => router.push("/rooms")}
            />
          </div>
        </div>

        {/* Practice modes */}
        <div>
          <h2 className="text-sm font-semibold uppercase tracking-wider mb-4" style={{ color: "var(--text-muted)" }}>
            Practice Modes
          </h2>
          <div className="space-y-3">
            <GameModeCard
              icon="🏳️"
              title="Guess the Flag"
              description="Identify the country from its flag. Test your vexillology knowledge!"
              tag="Popular"
              onClick={() => router.push("/play?mode=flag")}
            />
            <GameModeCard
              icon="🏛️"
              title="Capital Cities"
              description="Name the capital of each country. How well do you know world capitals?"
              onClick={() => router.push("/play?mode=capital")}
            />
            <GameModeCard
              icon="🗺️"
              title="Map Identification"
              description="Identify a country from its map outline. Geography expert mode!"
              onClick={() => router.push("/play?mode=map")}
            />
          </div>
        </div>
      </div>
    </div>
  );
}
