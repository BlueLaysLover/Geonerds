"use client";

import React, { createContext, useContext, useState, useCallback, useEffect } from "react";
import {
  onAuthStateChanged,
  signInWithPopup,
  signInWithEmailAndPassword,
  createUserWithEmailAndPassword,
  signOut,
  User as FirebaseUser,
} from "firebase/auth";
import { auth, googleProvider } from "@/lib/firebase";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080";

// ---------------------------------------------------------------------------
// Helper: build Authorization headers from the current Firebase user's token.
// In dev mode the backend also accepts ?uid= query params, but sending the
// Bearer token is the forward-compatible approach for production.
// ---------------------------------------------------------------------------
async function getAuthHeaders(): Promise<Record<string, string>> {
  const currentUser = auth.currentUser;
  if (!currentUser) return {};
  try {
    const token = await currentUser.getIdToken();
    return { Authorization: `Bearer ${token}` };
  } catch {
    return {};
  }
}

interface UserProfile {
  uid: string;
  username: string;
  email: string;
  rating: number;
  comp_wins: number;
  comp_losses: number;
  comp_draws: number;
  best_streaks: Record<string, number>;
  practice_score: number;
}

interface AuthContextType {
  firebaseUser: FirebaseUser | null;
  user: UserProfile | null;
  uid: string;
  loading: boolean;
  isLoggedIn: boolean;
  needsUsername: boolean;
  loginWithGoogle: () => Promise<void>;
  loginWithEmail: (email: string, password: string) => Promise<void>;
  signupWithEmail: (email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
  refreshProfile: () => Promise<void>;
  setUsername: (username: string) => Promise<boolean>;
  authError: string;
}

const AuthContext = createContext<AuthContextType>({
  firebaseUser: null,
  user: null,
  uid: "",
  loading: true,
  isLoggedIn: false,
  needsUsername: false,
  loginWithGoogle: async () => {},
  loginWithEmail: async () => {},
  signupWithEmail: async () => {},
  logout: async () => {},
  refreshProfile: async () => {},
  setUsername: async () => false,
  authError: "",
});

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [firebaseUser, setFirebaseUser] = useState<FirebaseUser | null>(null);
  const [user, setUser] = useState<UserProfile | null>(null);
  const [uid, setUid] = useState<string>("");
  const [loading, setLoading] = useState(true);
  const [needsUsername, setNeedsUsername] = useState(false);
  const [authError, setAuthError] = useState("");

  const fetchProfile = useCallback(async (id: string, email?: string, displayName?: string) => {
    try {
      const params = new URLSearchParams({ uid: id });
      if (email) params.set("email", email);
      if (displayName) params.set("username", displayName);
      const headers = await getAuthHeaders();
      const res = await fetch(`${API_BASE}/api/profile?${params.toString()}`, { headers });
      if (res.ok) {
        const data = await res.json();
        setUser(data);
        // Check if username is auto-generated (starts with "Player_")
        if (data.username && data.username.startsWith("Player_")) {
          setNeedsUsername(true);
        } else {
          setNeedsUsername(false);
        }
      }
    } catch (err) {
      console.error("Failed to fetch profile:", err);
    }
  }, []);

  useEffect(() => {
    const unsubscribe = onAuthStateChanged(auth, async (fbUser) => {
      setFirebaseUser(fbUser);
      if (fbUser) {
        setUid(fbUser.uid);
        await fetchProfile(fbUser.uid, fbUser.email || "", fbUser.displayName || "");
      } else {
        setUid("");
        setUser(null);
        setNeedsUsername(false);
      }
      setLoading(false);
    });

    return () => unsubscribe();
  }, [fetchProfile]);

  const loginWithGoogle = useCallback(async () => {
    setAuthError("");
    try {
      await signInWithPopup(auth, googleProvider);
    } catch (err: any) {
      console.error("Google login error:", err);
      setAuthError(err.message || "Google login failed");
    }
  }, []);

  const loginWithEmail = useCallback(async (email: string, password: string) => {
    setAuthError("");
    try {
      await signInWithEmailAndPassword(auth, email, password);
    } catch (err: any) {
      console.error("Email login error:", err);
      if (err.code === "auth/user-not-found" || err.code === "auth/invalid-credential") {
        setAuthError("Invalid email or password");
      } else if (err.code === "auth/wrong-password") {
        setAuthError("Wrong password");
      } else {
        setAuthError(err.message || "Login failed");
      }
    }
  }, []);

  const signupWithEmail = useCallback(async (email: string, password: string) => {
    setAuthError("");
    try {
      await createUserWithEmailAndPassword(auth, email, password);
    } catch (err: any) {
      console.error("Signup error:", err);
      if (err.code === "auth/email-already-in-use") {
        setAuthError("Email already in use. Try logging in.");
      } else if (err.code === "auth/weak-password") {
        setAuthError("Password must be at least 6 characters");
      } else {
        setAuthError(err.message || "Signup failed");
      }
    }
  }, []);

  const logout = useCallback(async () => {
    await signOut(auth);
    setUser(null);
    setUid("");
    setNeedsUsername(false);
  }, []);

  const refreshProfile = useCallback(async () => {
    if (uid) {
      await fetchProfile(uid);
    }
  }, [uid, fetchProfile]);

  const setUsernameHandler = useCallback(async (username: string): Promise<boolean> => {
    if (!uid) return false;
    try {
      const headers = await getAuthHeaders();
      const res = await fetch(`${API_BASE}/api/set-username`, {
        method: "POST",
        headers: { "Content-Type": "application/json", ...headers },
        body: JSON.stringify({ uid, username }),
      });
      if (res.ok) {
        setNeedsUsername(false);
        await fetchProfile(uid);
        return true;
      } else {
        const data = await res.json().catch(() => ({}));
        setAuthError(data.error || "Failed to set username");
        return false;
      }
    } catch (err) {
      console.error("Set username error:", err);
      setAuthError("Network error");
      return false;
    }
  }, [uid, fetchProfile]);

  return (
    <AuthContext.Provider
      value={{
        firebaseUser,
        user,
        uid,
        loading,
        isLoggedIn: !!firebaseUser && !!user,
        needsUsername,
        loginWithGoogle,
        loginWithEmail,
        signupWithEmail,
        logout,
        refreshProfile,
        setUsername: setUsernameHandler,
        authError,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  return useContext(AuthContext);
}
