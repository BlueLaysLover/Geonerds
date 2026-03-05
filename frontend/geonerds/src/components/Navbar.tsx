"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useAuth } from "@/context/AuthContext";
import { useWebSocket } from "@/context/WebSocketContext";
import OnlineUsersBar from "./OnlineUsersBar";

export default function Navbar() {
  const pathname = usePathname();
  const { user, isLoggedIn, logout } = useAuth();
  const { connected, competitiveLocked } = useWebSocket();

  const navItems = [
    { href: "/dashboard", label: "Home", icon: "🌍" },
    { href: "/rooms", label: "Rooms", icon: "🏠" },
    { href: "/leaderboard", label: "Leaderboard", icon: "🏆" },
    { href: "/profile", label: "Profile", icon: "👤" },
  ];

  return (
    <>
      <nav className="sticky top-0 z-50 border-b" style={{ backgroundColor: "var(--bg-secondary)", borderColor: "var(--border)" }}>
        <div className="max-w-6xl mx-auto px-4 h-14 flex items-center justify-between">
          {/* Logo */}
          <Link
            href={competitiveLocked ? "#" : "/dashboard"}
            className="flex items-center gap-2 no-underline"
            onClick={competitiveLocked ? (e) => e.preventDefault() : undefined}
            style={competitiveLocked ? { opacity: 0.4, cursor: "not-allowed" } : undefined}
          >
            <span className="text-xl font-bold" style={{ color: "var(--accent)" }}>Geo</span>
            <span className="text-xl font-bold" style={{ color: "var(--text-secondary)" }}>Nerds</span>
          </Link>

          {/* Nav links */}
          <div className="flex items-center gap-1">
            {competitiveLocked && (
              <span className="text-xs px-2 py-1 rounded mr-2" style={{ backgroundColor: "rgba(239, 68, 68, 0.15)", color: "var(--danger)" }}>
                🔒 Competitive active
              </span>
            )}
            {navItems.map((item) => {
              const isActive = pathname === item.href;
              return (
                <Link
                  key={item.href}
                  href={competitiveLocked ? "#" : item.href}
                  onClick={competitiveLocked ? (e) => e.preventDefault() : undefined}
                  className="px-3 py-2 rounded-lg text-sm no-underline transition-colors"
                  style={{
                    backgroundColor: isActive ? "var(--accent-muted)" : "transparent",
                    color: isActive ? "var(--accent)" : "var(--text-secondary)",
                    ...(competitiveLocked ? { opacity: 0.3, cursor: "not-allowed", pointerEvents: "auto" as const } : {}),
                  }}
                >
                  <span className="mr-1">{item.icon}</span>
                  {item.label}
                </Link>
              );
            })}
          </div>

          {/* Right side: status + user */}
          <div className="flex items-center gap-3">
            {/* Connection indicator */}
            <div className="flex items-center gap-1.5">
              <div
                className="w-2 h-2 rounded-full"
                style={{ backgroundColor: connected ? "var(--accent)" : "var(--danger)" }}
              />
              <span className="text-xs" style={{ color: "var(--text-muted)" }}>
                {connected ? "Live" : "Offline"}
              </span>
            </div>

            {isLoggedIn && user && (
              <div className="flex items-center gap-2">
                <span className="text-sm font-medium px-2 py-1 rounded" style={{ backgroundColor: "var(--bg-card)", color: "var(--gold)" }}>
                  ⭐ {user.rating}
                </span>
                <span className="text-sm" style={{ color: "var(--text-secondary)" }}>
                  {user.username}
                </span>
                <button
                  onClick={competitiveLocked ? undefined : logout}
                  disabled={competitiveLocked}
                  className="text-xs px-2 py-1 rounded border cursor-pointer"
                  style={{
                    borderColor: "var(--border)",
                    color: "var(--text-muted)",
                    backgroundColor: "transparent",
                    ...(competitiveLocked ? { opacity: 0.3, cursor: "not-allowed" } : {}),
                  }}
                >
                  Logout
                </button>
              </div>
            )}
          </div>
        </div>
      </nav>
      <OnlineUsersBar />
    </>
  );
}
