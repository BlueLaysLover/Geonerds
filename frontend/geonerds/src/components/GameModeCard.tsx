"use client";

interface GameModeCardProps {
  icon: string;
  title: string;
  description: string;
  tag?: string;
  tagColor?: string;
  onClick: () => void;
  disabled?: boolean;
}

export default function GameModeCard({ icon, title, description, tag, tagColor, onClick, disabled }: GameModeCardProps) {
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      className="w-full text-left p-5 rounded-xl border transition-all duration-200 cursor-pointer group"
      style={{
        backgroundColor: "var(--bg-card)",
        borderColor: "var(--border)",
        opacity: disabled ? 0.5 : 1,
      }}
      onMouseEnter={(e) => {
        if (!disabled) {
          e.currentTarget.style.borderColor = "var(--accent)";
          e.currentTarget.style.backgroundColor = "var(--bg-hover)";
        }
      }}
      onMouseLeave={(e) => {
        e.currentTarget.style.borderColor = "var(--border)";
        e.currentTarget.style.backgroundColor = "var(--bg-card)";
      }}
    >
      <div className="flex items-start gap-4">
        <div
          className="w-12 h-12 rounded-lg flex items-center justify-center text-2xl flex-shrink-0"
          style={{ backgroundColor: "var(--accent-muted)" }}
        >
          {icon}
        </div>
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-2 mb-1">
            <h3 className="font-semibold text-base" style={{ color: "var(--text-primary)" }}>
              {title}
            </h3>
            {tag && (
              <span
                className="text-xs px-2 py-0.5 rounded-full font-medium"
                style={{
                  backgroundColor: tagColor === "gold" ? "rgba(251, 191, 36, 0.15)" : "var(--accent-muted)",
                  color: tagColor === "gold" ? "var(--gold)" : "var(--accent)",
                }}
              >
                {tag}
              </span>
            )}
          </div>
          <p className="text-sm" style={{ color: "var(--text-muted)" }}>
            {description}
          </p>
        </div>
        <div
          className="text-lg flex-shrink-0 transition-transform group-hover:translate-x-1"
          style={{ color: "var(--text-muted)" }}
        >
          →
        </div>
      </div>
    </button>
  );
}
