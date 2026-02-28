"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useAuth } from "@/context/AuthContext";
import { useWebSocket } from "@/context/WebSocketContext";
import OnlineUsersBar from "./OnlineUsersBar";

export default function Navbar() {
  const pathname = usePathname();
  const { user, isLoggedIn, logout } = useAuth();
  const { connected } = useWebSocket();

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
          <Link href="/dashboard" className="flex items-center gap-2 no-underline">
            <span className="text-xl font-bold" style={{ color: "var(--accent)" }}>Geo</span>
            <span className="text-xl font-bold" style={{ color: "var(--text-secondary)" }}>Nerds</span>
          </Link>

          {/* Nav links */}
          <div className="flex items-center gap-1">
            {navItems.map((item) => {
              const isActive = pathname === item.href;
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  className="px-3 py-2 rounded-lg text-sm no-underline transition-colors"
                  style={{
                    backgroundColor: isActive ? "var(--accent-muted)" : "transparent",
                    color: isActive ? "var(--accent)" : "var(--text-secondary)",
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
                  onClick={logout}
                  className="text-xs px-2 py-1 rounded border cursor-pointer"
                  style={{ borderColor: "var(--border)", color: "var(--text-muted)", backgroundColor: "transparent" }}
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
