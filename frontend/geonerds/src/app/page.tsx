"use client";

import { useState, useEffect } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/context/AuthContext";

export default function LoginPage() {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [isSignup, setIsSignup] = useState(false);
  const [busy, setBusy] = useState(false);
  const { loginWithGoogle, loginWithEmail, signupWithEmail, isLoggedIn, loading, authError } = useAuth();
  const router = useRouter();

  // Redirect once authenticated
  useEffect(() => {
    if (!loading && isLoggedIn) {
      router.push("/dashboard");
    }
  }, [isLoggedIn, loading, router]);

  // Show nothing while Firebase checks existing session
  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center" style={{ backgroundColor: "var(--bg-primary)" }}>
        <div className="text-center animate-fade-in">
          <div className="text-5xl mb-4">🌍</div>
          <p style={{ color: "var(--text-muted)" }}>Loading...</p>
        </div>
      </div>
    );
  }

  if (isLoggedIn) return null;

  const handleEmailAuth = async () => {
    if (!email.trim() || !password.trim()) return;
    setBusy(true);
    try {
      if (isSignup) {
        await signupWithEmail(email.trim(), password);
      } else {
        await loginWithEmail(email.trim(), password);
      }
    } finally {
      setBusy(false);
    }
  };

  const handleGoogle = async () => {
    setBusy(true);
    try {
      await loginWithGoogle();
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center px-4" style={{ backgroundColor: "var(--bg-primary)" }}>
      {/* Background glow */}
      <div className="fixed inset-0 pointer-events-none overflow-hidden">
        <div
          className="absolute top-1/4 left-1/2 -translate-x-1/2 w-96 h-96 rounded-full opacity-10"
          style={{ background: "radial-gradient(circle, var(--accent) 0%, transparent 70%)" }}
        />
      </div>

      <div className="relative z-10 w-full max-w-sm">
        {/* Logo */}
        <div className="text-center mb-10">
          <div className="text-5xl mb-4">🌍</div>
          <h1 className="text-3xl font-bold mb-1">
            <span style={{ color: "var(--accent)" }}>Geo</span>
            <span style={{ color: "var(--text-secondary)" }}>Nerds</span>
          </h1>
          <p className="text-sm" style={{ color: "var(--text-muted)" }}>
            Real-time geography quiz battles
          </p>
        </div>

        {/* Auth card */}
        <div className="p-6 rounded-2xl border" style={{ backgroundColor: "var(--bg-secondary)", borderColor: "var(--border)" }}>
          <h2 className="text-lg font-semibold mb-1" style={{ color: "var(--text-primary)" }}>
            {isSignup ? "Create Account" : "Welcome Back"}
          </h2>
          <p className="text-xs mb-5" style={{ color: "var(--text-muted)" }}>
            {isSignup ? "Sign up to start your journey" : "Sign in to continue your journey"}
          </p>

          {/* Error message */}
          {authError && (
            <div className="mb-4 px-3 py-2 rounded-lg text-sm" style={{ backgroundColor: "rgba(239,68,68,0.1)", color: "var(--danger)" }}>
              {authError}
            </div>
          )}

          {/* Google login */}
          <button
            onClick={handleGoogle}
            disabled={busy}
            className="w-full py-3 rounded-xl font-medium text-sm cursor-pointer border transition-colors flex items-center justify-center gap-3 mb-4"
            style={{
              backgroundColor: "var(--bg-card)",
              borderColor: "var(--border)",
              color: "var(--text-primary)",
              opacity: busy ? 0.6 : 1,
            }}
            onMouseEnter={(e) => { e.currentTarget.style.borderColor = "var(--accent)"; }}
            onMouseLeave={(e) => { e.currentTarget.style.borderColor = "var(--border)"; }}
          >
            <svg width="18" height="18" viewBox="0 0 24 24">
              <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 01-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" />
              <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" />
              <path fill="#FBBC05" d="M5.84 14.09A6.97 6.97 0 015.49 12c0-.72.13-1.43.35-2.09V7.07H2.18A11.01 11.01 0 001 12c0 1.78.43 3.45 1.18 4.93l3.66-2.84z" />
              <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" />
            </svg>
            Continue with Google
          </button>

          {/* Divider */}
          <div className="flex items-center gap-3 mb-4">
            <div className="flex-1 h-px" style={{ backgroundColor: "var(--border)" }} />
            <span className="text-xs" style={{ color: "var(--text-muted)" }}>or</span>
            <div className="flex-1 h-px" style={{ backgroundColor: "var(--border)" }} />
          </div>

          {/* Email + Password */}
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            placeholder="Email"
            className="w-full px-4 py-3 rounded-xl border text-sm mb-3 outline-none"
            style={{
              backgroundColor: "var(--bg-card)",
              borderColor: "var(--border)",
              color: "var(--text-primary)",
            }}
            onFocus={(e) => (e.target.style.borderColor = "var(--accent)")}
            onBlur={(e) => (e.target.style.borderColor = "var(--border)")}
          />

          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && handleEmailAuth()}
            placeholder="Password"
            className="w-full px-4 py-3 rounded-xl border text-sm mb-4 outline-none"
            style={{
              backgroundColor: "var(--bg-card)",
              borderColor: "var(--border)",
              color: "var(--text-primary)",
            }}
            onFocus={(e) => (e.target.style.borderColor = "var(--accent)")}
            onBlur={(e) => (e.target.style.borderColor = "var(--border)")}
          />

          <button
            onClick={handleEmailAuth}
            disabled={busy || !email.trim() || !password.trim()}
            className="w-full py-3 rounded-xl font-medium text-sm cursor-pointer border-0 transition-opacity"
            style={{
              backgroundColor: "var(--accent)",
              color: "var(--bg-primary)",
              opacity: busy || !email.trim() || !password.trim() ? 0.5 : 1,
            }}
          >
            {busy ? "Please wait..." : isSignup ? "Create Account" : "Sign In"}
          </button>

          {/* Toggle sign up / sign in */}
          <div className="mt-4 text-center">
            <button
              onClick={() => { setIsSignup(!isSignup); }}
              className="text-sm cursor-pointer border-0 bg-transparent"
              style={{ color: "var(--accent)" }}
            >
              {isSignup ? "Already have an account? Sign In" : "Don't have an account? Sign Up"}
            </button>
          </div>
        </div>

        {/* Footer */}
        <div className="mt-6 text-center">
          <p className="text-xs" style={{ color: "var(--text-muted)" }}>
            🏳️ Flags · 🏛️ Capitals · 🗺️ Maps · ⚔️ Competitive 1v1
          </p>
        </div>
      </div>
    </div>
  );
}
