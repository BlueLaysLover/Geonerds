"use client";

import { useState, useEffect, useRef } from "react";
import { useAuth } from "@/context/AuthContext";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080";

export default function UsernamePrompt() {
  const { needsUsername, setUsername, authError } = useAuth();
  const [value, setValue] = useState("");
  const [checking, setChecking] = useState(false);
  const [available, setAvailable] = useState<boolean | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const debounceRef = useRef<NodeJS.Timeout | null>(null);

  // Debounced availability check
  useEffect(() => {
    if (value.length < 3) {
      setAvailable(null);
      return;
    }
    setChecking(true);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(async () => {
      try {
        const res = await fetch(`${API_BASE}/api/check-username?username=${encodeURIComponent(value)}`);
        if (res.ok) {
          const data = await res.json();
          setAvailable(data.available);
          if (!data.available && data.reason) {
            setError(data.reason);
          } else {
            setError("");
          }
        }
      } catch {
        setError("Could not check availability");
      } finally {
        setChecking(false);
      }
    }, 400);
    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
  }, [value]);

  if (!needsUsername) return null;

  const handleSubmit = async () => {
    if (value.length < 3 || value.length > 20 || available !== true) return;
    setSubmitting(true);
    setError("");
    const ok = await setUsername(value);
    if (!ok) {
      setError(authError || "Failed to set username");
    }
    setSubmitting(false);
  };

  const isValid = value.length >= 3 && value.length <= 20 && /^[a-zA-Z0-9_-]+$/.test(value);

  return (
    <div className="fixed inset-0 z-[100] flex items-center justify-center" style={{ backgroundColor: "rgba(0,0,0,0.7)" }}>
      <div className="w-full max-w-sm p-6 rounded-2xl border animate-fade-in" style={{ backgroundColor: "var(--bg-secondary)", borderColor: "var(--border)" }}>
        <div className="text-center mb-6">
          <div className="text-4xl mb-2">🌍</div>
          <h2 className="text-xl font-bold" style={{ color: "var(--text-primary)" }}>Choose Your Username</h2>
          <p className="text-xs mt-1" style={{ color: "var(--text-muted)" }}>
            This will be visible to other players. Must be unique.
          </p>
        </div>

        <div className="relative mb-4">
          <input
            type="text"
            value={value}
            onChange={(e) => setValue(e.target.value.replace(/[^a-zA-Z0-9_-]/g, ""))}
            onKeyDown={(e) => e.key === "Enter" && handleSubmit()}
            placeholder="e.g. GeoMaster42"
            maxLength={20}
            className="w-full px-4 py-3 rounded-xl border text-sm outline-none pr-10"
            style={{
              backgroundColor: "var(--bg-card)",
              borderColor: available === true ? "var(--accent)" : available === false ? "var(--danger)" : "var(--border)",
              color: "var(--text-primary)",
            }}
            autoFocus
          />
          {/* Status indicator */}
          <div className="absolute right-3 top-1/2 -translate-y-1/2">
            {checking && <span className="text-xs" style={{ color: "var(--text-muted)" }}>⏳</span>}
            {!checking && available === true && <span style={{ color: "var(--accent)" }}>✓</span>}
            {!checking && available === false && <span style={{ color: "var(--danger)" }}>✗</span>}
          </div>
        </div>

        {/* Validation hints */}
        <div className="mb-4 text-xs space-y-1" style={{ color: "var(--text-muted)" }}>
          <div style={{ color: value.length >= 3 ? "var(--accent)" : "var(--text-muted)" }}>
            {value.length >= 3 ? "✓" : "○"} At least 3 characters
          </div>
          <div style={{ color: value.length <= 20 ? "var(--accent)" : "var(--danger)" }}>
            {value.length <= 20 ? "✓" : "✗"} Max 20 characters
          </div>
          <div style={{ color: isValid || value.length === 0 ? "var(--accent)" : "var(--danger)" }}>
            {isValid || value.length === 0 ? "✓" : "✗"} Letters, numbers, _ and - only
          </div>
        </div>

        {error && (
          <div className="mb-4 px-3 py-2 rounded-lg text-xs" style={{ backgroundColor: "rgba(239,68,68,0.1)", color: "var(--danger)" }}>
            {error}
          </div>
        )}

        <button
          onClick={handleSubmit}
          disabled={!isValid || available !== true || submitting}
          className="w-full py-3 rounded-xl font-medium text-sm cursor-pointer border-0 transition-opacity"
          style={{
            backgroundColor: "var(--accent)",
            color: "var(--bg-primary)",
            opacity: !isValid || available !== true || submitting ? 0.5 : 1,
          }}
        >
          {submitting ? "Setting username..." : "Continue"}
        </button>
      </div>
    </div>
  );
}
