"use client";

interface ScoreBoardProps {
  scoreboard: { uid: string; username?: string; score: number }[];
  elo?: {
    winner: string;
    winner_name?: string;
    [uid: string]: any;
  };
  names?: Record<string, string>;
  roomType: string;
  currentUid: string;
  disconnect?: boolean;
  disconnectedUid?: string;
  onPlayAgain: () => void;
  onGoHome: () => void;
}

export default function ScoreBoard({ scoreboard, elo, names, roomType, currentUid, disconnect, disconnectedUid, onPlayAgain, onGoHome }: ScoreBoardProps) {
  const sorted = [...scoreboard].sort((a, b) => b.score - a.score);

  // Helper to resolve display name: prefer entry.username, then names map, then fallback
  const displayName = (uid: string, entryUsername?: string) => {
    if (entryUsername) return entryUsername;
    if (names?.[uid]) return names[uid];
    return "Player";
  };

  return (
    <div className="animate-fade-in max-w-lg mx-auto">
      <div className="text-center mb-8">
        <div className="text-4xl mb-2">🏆</div>
        <h2 className="text-2xl font-bold" style={{ color: "var(--text-primary)" }}>
          Game Over
        </h2>
        <p className="text-sm mt-1" style={{ color: "var(--text-muted)" }}>
          {roomType === "competitive" ? "Competitive Match" : "Practice Round"} Complete
        </p>
      </div>

      {/* Scoreboard */}
      <div className="rounded-xl border overflow-hidden mb-6" style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}>
        {sorted.map((entry, idx) => {
          const isMe = entry.uid === currentUid;
          const medal = idx === 0 ? "🥇" : idx === 1 ? "🥈" : idx === 2 ? "🥉" : `#${idx + 1}`;
          const eloData = elo?.[entry.uid];
          const name = displayName(entry.uid, entry.username);

          return (
            <div
              key={entry.uid}
              className="flex items-center justify-between px-5 py-4 border-b last:border-b-0"
              style={{
                borderColor: "var(--border)",
                backgroundColor: isMe ? "var(--accent-muted)" : "transparent",
              }}
            >
              <div className="flex items-center gap-3">
                <span className="text-lg w-8 text-center">{medal}</span>
                <div>
                  <span className="font-medium text-sm" style={{ color: isMe ? "var(--accent)" : "var(--text-primary)" }}>
                    {name} {isMe && "(You)"}
                  </span>
                  {eloData && (
                    <div className="text-xs mt-0.5" style={{ color: eloData.rating_change >= 0 ? "var(--accent)" : "var(--danger)" }}>
                      {eloData.rating_before} → {eloData.rating_after}
                      {" "}({eloData.rating_change >= 0 ? "+" : ""}{eloData.rating_change})
                    </div>
                  )}
                </div>
              </div>
              <span className="font-bold text-lg" style={{ color: "var(--accent)" }}>
                {entry.score}
              </span>
            </div>
          );
        })}
      </div>

      {/* Disconnect notice */}
      {disconnect && disconnectedUid && (
        <div className="text-center mb-4 p-3 rounded-xl border" style={{ backgroundColor: "rgba(239, 68, 68, 0.1)", borderColor: "var(--danger)" }}>
          <span className="text-sm" style={{ color: "var(--danger)" }}>
            ⚡ {disconnectedUid === currentUid ? "You disconnected" : (names?.[disconnectedUid] || "Opponent") + " disconnected"} — rating penalty applied
          </span>
        </div>
      )}

      {/* ELO summary for competitive */}
      {elo && elo.winner && (
        <div className="text-center mb-6 p-4 rounded-xl border" style={{ backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}>
          <span className="text-sm" style={{ color: "var(--text-secondary)" }}>
            Winner: <span className="font-bold" style={{ color: "var(--gold)" }}>{elo.winner_name || displayName(elo.winner)}</span>
          </span>
        </div>
      )}

      {/* Actions */}
      <div className="flex gap-3">
        <button
          onClick={onPlayAgain}
          className="flex-1 py-3 rounded-xl font-medium text-sm cursor-pointer border-0"
          style={{ backgroundColor: "var(--accent)", color: "var(--bg-primary)" }}
        >
          Play Again
        </button>
        <button
          onClick={onGoHome}
          className="flex-1 py-3 rounded-xl font-medium text-sm cursor-pointer border"
          style={{ backgroundColor: "transparent", borderColor: "var(--border)", color: "var(--text-secondary)" }}
        >
          Back to Home
        </button>
      </div>
    </div>
  );
}
