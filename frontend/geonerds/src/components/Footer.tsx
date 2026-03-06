"use client";

export default function Footer() {
  return (
    <footer className="w-full py-6 mt-auto text-center">
      {/* Tip */}
      <div className="max-w-md mx-auto mb-3 px-4">
        <div className="p-2.5 rounded-lg border" style={{ backgroundColor: "rgba(234, 179, 8, 0.08)", borderColor: "rgba(234, 179, 8, 0.25)" }}>
          <p className="text-xs" style={{ color: "var(--warning)" }}>
            💡 Seeing &quot;Already in a room&quot; error? Just refresh the page.
          </p>
        </div>
      </div>
      {/* Credits */}
      <p className="text-xs" style={{ color: "var(--text-muted)" }}>
        🏳️ Flags · 🏛️ Capitals · 🗺️ Maps · ⚔️ Competitive 1v1
      </p>
      <p className="text-xs mt-1.5" style={{ color: "var(--text-muted)" }}>
        Made by <a href="https://www.bluelayslover.tech/" target="_blank" rel="noopener noreferrer" className="font-semibold no-underline hover:underline" style={{ color: "var(--accent)" }}>BlueLaysLover</a>
      </p>
    </footer>
  );
}

