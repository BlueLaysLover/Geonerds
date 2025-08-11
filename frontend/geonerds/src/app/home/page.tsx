"use client";

import { useState } from "react";

export default function HomePage() {
  const [isMenuOpen, setIsMenuOpen] = useState(false);

  const gameStats = {
    totalPlayers: "50k+",
    averageAccuracy: "73%",
    gamesPlayed: "1.2M+",
    countriesLearned: "195",
  };

  const gameFeatures = [
    {
      title: "Real-Time Battles",
      description: "Challenge players worldwide in live 1v1 geography duels",
      icon: "⚡",
    },
    {
      title: "Global Leaderboards",
      description: "Climb the rankings and compete for the top spot",
      icon: "🏆",
    },
    {
      title: "Multiple Categories",
      description: "Countries, capitals, flags, landmarks, and more",
      icon: "🌍",
    },
    {
      title: "Progress Tracking",
      description: "Track your improvement and knowledge gaps",
      icon: "📊",
    },
  ];

  const quickPlayModes = [
    { name: "Countries", icon: "🗺️", time: "30s" },
    { name: "Capitals", icon: "🏛️", time: "45s" },
    { name: "Flags", icon: "🏳️", time: "60s" },
    { name: "Mixed", icon: "🌐", time: "90s" },
  ];

  return (
    <div className="font-mono">
      {/* Navigation */}
      <nav className="flex items-center justify-between p-6 border-b border-[#464852]">
        <div className="flex items-center space-x-8">
          <div className="text-2xl font-bold">
            <span className="text-[#e2b714]">Geo</span>
            <span className="text-[#646669]">Nerds</span>
          </div>

          {/* Desktop Navigation */}
          <div className="hidden md:flex space-x-6 text-sm">
            <button className="text-[#d1d5db] hover:text-[#e2b714] transition-colors">
              play
            </button>
            <button className="text-[#646669] hover:text-[#d1d5db] transition-colors">
              leaderboard
            </button>
            <button className="text-[#646669] hover:text-[#d1d5db] transition-colors">
              stats
            </button>
            <button className="text-[#646669] hover:text-[#d1d5db] transition-colors">
              about
            </button>
          </div>
        </div>

        {/* User Actions */}
        <div className="flex items-center space-x-4">
          <div className="hidden sm:flex text-xs text-[#646669] space-x-4">
            <span>
              online: <span className="text-[#e2b714]">1,247</span>
            </span>
            <span>
              rating: <span className="text-[#e2b714]">1,832</span>
            </span>
          </div>

          <button className="bg-[#323537] hover:bg-[#3a3c3f] px-4 py-2 rounded-lg text-sm transition-colors border border-[#464852] hover:border-[#e2b714]">
            login
          </button>

          {/* Mobile Menu Toggle */}
          <button
            className="md:hidden"
            onClick={() => setIsMenuOpen(!isMenuOpen)}>
            <div className="w-5 h-5 flex flex-col justify-center space-y-1">
              <div className="w-full h-0.5 bg-[#646669]"></div>
              <div className="w-full h-0.5 bg-[#646669]"></div>
              <div className="w-full h-0.5 bg-[#646669]"></div>
            </div>
          </button>
        </div>
      </nav>

      {/* Mobile Menu */}
      {isMenuOpen && (
        <div className="md:hidden bg-[#323537] border-b border-[#464852] p-4">
          <div className="space-y-2 text-sm">
            <button className="block text-[#d1d5db] hover:text-[#e2b714] transition-colors">
              play
            </button>
            <button className="block text-[#646669] hover:text-[#d1d5db] transition-colors">
              leaderboard
            </button>
            <button className="block text-[#646669] hover:text-[#d1d5db] transition-colors">
              stats
            </button>
            <button className="block text-[#646669] hover:text-[#d1d5db] transition-colors">
              about
            </button>
          </div>
        </div>
      )}

      <main className="flex items-center justify-center min-h-[calc(100vh-200px)] px-6">
        {/* Centered Hero Section */}
        <section className="text-center max-w-4xl mx-auto">
          <h1 className="text-5xl md:text-7xl font-bold mb-8">
            <span className="text-[#e2b714]">Geo</span>
            <span className="text-[#646669]">Nerds</span>
          </h1>

          <p className="text-xl text-[#646669] mb-12 max-w-xl mx-auto">
            fast-paced geography battles against players worldwide
          </p>

          {/* Quick Play Modes */}
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-12">
            {quickPlayModes.map((mode) => (
              <button
                key={mode.name}
                className="bg-[#323537] p-6 rounded-lg border border-[#464852] hover:border-[#e2b714] hover:bg-[#3a3c3f] transition-all duration-200 group">
                <div className="text-3xl mb-2 group-hover:scale-110 transition-transform">
                  {mode.icon}
                </div>
                <div className="font-semibold text-[#d1d5db] text-sm">
                  {mode.name}
                </div>
              </button>
            ))}
          </div>

          <div className="flex flex-col sm:flex-row gap-4 justify-center">
            <button className="bg-[#e2b714] text-[#2c2e31] px-8 py-4 rounded-lg font-semibold hover:bg-[#f4c430] transition-all duration-200 text-lg">
              start battle
            </button>
            <button className="bg-[#323537] text-[#d1d5db] px-8 py-4 rounded-lg font-semibold hover:bg-[#3a3c3f] transition-all duration-200 border border-[#464852] hover:border-[#e2b714] text-lg">
              practice
            </button>
          </div>
        </section>
      </main>

      {/* Footer */}
      <footer className="border-t border-[#464852] p-4">
        <div className="text-center text-sm text-[#646669]">
          © 2025 GeoNerds (BlueLaysLover)
        </div>
      </footer>
    </div>
  );
}
