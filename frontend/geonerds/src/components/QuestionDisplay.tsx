"use client";

import { useState, useEffect, useMemo, useRef } from "react";
import MapRenderer from "./MapRenderer";

interface QuestionDisplayProps {
  question: {
    index: number;
    mode_id: string;
    payload: any;
    time_limit_ms: number;
    difficulty: number;
  };
  questionStartTime: number;
  questionsPerGame: number; // 0 = infinite
  onAnswer: (answer: string) => void;
  lastResult: {
    correct: boolean;
    correct_answer: string;
    score_delta: number;
    new_score: number;
    new_streak: number;
  } | null;
  score: number;
  streak: number;
}

export default function QuestionDisplay({
  question,
  questionStartTime,
  questionsPerGame,
  onAnswer,
  lastResult,
  score,
  streak,
}: QuestionDisplayProps) {
  const [timeLeft, setTimeLeft] = useState(question.time_limit_ms);
  const [selected, setSelected] = useState<string | null>(null);
  const timeoutFiredRef = useRef(false);

  // Timer + auto-timeout
  useEffect(() => {
    setTimeLeft(question.time_limit_ms);
    setSelected(null);
    timeoutFiredRef.current = false;

    const interval = setInterval(() => {
      const elapsed = Date.now() - questionStartTime;
      const remaining = Math.max(0, question.time_limit_ms - elapsed);
      setTimeLeft(remaining);

      // Auto-submit timeout answer when timer expires
      if (remaining <= 0 && !timeoutFiredRef.current) {
        timeoutFiredRef.current = true;
        onAnswer("__timeout__");
      }
    }, 100);
    return () => clearInterval(interval);
  }, [question.index, questionStartTime, question.time_limit_ms, onAnswer]);

  const timePercent = (timeLeft / question.time_limit_ms) * 100;
  const timerColor = timePercent > 50 ? "var(--accent)" : timePercent > 20 ? "var(--warning)" : "var(--danger)";

  const handleAnswer = (answer: string) => {
    if (selected !== null) return;
    setSelected(answer);
    onAnswer(answer);
  };

  const payload = question.payload;

  const modeLabel = useMemo(() => {
    switch (question.mode_id) {
      case "flag": return "🏳️ Flag";
      case "capital": return "🏛️ Capital";
      case "map": return "🗺️ Map";
      default: return question.mode_id;
    }
  }, [question.mode_id]);

  // Question counter display
  const questionCounter = questionsPerGame > 0
    ? `${question.index + 1} / ${questionsPerGame}`
    : `#${question.index + 1}`;

  return (
    <div className="animate-fade-in">
      {/* Header bar */}
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center gap-3">
          <span className="text-sm font-medium px-2.5 py-1 rounded-lg" style={{ backgroundColor: "var(--bg-card)", color: "var(--text-secondary)" }}>
            {questionCounter}
          </span>
          <span className="text-sm px-2.5 py-1 rounded-lg" style={{ backgroundColor: "var(--accent-muted)", color: "var(--accent)" }}>
            {modeLabel}
          </span>
        </div>
        <div className="flex items-center gap-3">
          <span className="text-sm" style={{ color: "var(--gold)" }}>
            🔥 {streak}
          </span>
          <span className="text-sm font-semibold" style={{ color: "var(--accent)" }}>
            {score} pts
          </span>
        </div>
      </div>

      {/* Timer bar */}
      <div className="w-full h-1.5 rounded-full mb-6" style={{ backgroundColor: "var(--bg-card)" }}>
        <div
          className="h-full rounded-full transition-all duration-100"
          style={{ width: `${timePercent}%`, backgroundColor: timerColor }}
        />
      </div>

      {/* Question content */}
      <div className="text-center mb-8">
        {question.mode_id === "flag" && payload.flag_image_url && (
          <div className="mb-6">
            <p className="text-lg mb-4" style={{ color: "var(--text-secondary)" }}>
              Which country does this flag belong to?
            </p>
            <img
              src={payload.flag_image_url}
              alt="Flag"
              className="mx-auto rounded-lg shadow-lg border"
              style={{ maxWidth: 280, borderColor: "var(--border)" }}
            />
          </div>
        )}

        {question.mode_id === "capital" && payload.country && (
          <div className="mb-6">
            <p className="text-lg mb-2" style={{ color: "var(--text-secondary)" }}>
              What is the capital of
            </p>
            <p className="text-2xl font-bold" style={{ color: "var(--text-primary)" }}>
              {payload.country.name}
            </p>
          </div>
        )}

        {question.mode_id === "map" && (
          <div className="mb-6">
            <p className="text-lg mb-4" style={{ color: "var(--text-secondary)" }}>
              Identify the highlighted country
            </p>
            {payload.highlight_code ? (
              <MapRenderer highlightCode={payload.highlight_code} />
            ) : (
              <div
                className="mx-auto rounded-lg border p-4 text-sm"
                style={{ maxWidth: 400, backgroundColor: "var(--bg-card)", borderColor: "var(--border)", color: "var(--text-muted)" }}
              >
                🗺️ Map data unavailable
              </div>
            )}
          </div>
        )}
      </div>

      {/* Options — wider for map mode so they sit nicely under the full-width map */}
      <div className={`grid grid-cols-2 gap-3 mx-auto ${question.mode_id === "map" ? "max-w-2xl" : "max-w-lg"}`}>
        {(payload.options || []).map((option: any, idx: number) => {
          const value = typeof option === "string" ? option : option.code?.toLowerCase();
          const label = typeof option === "string" ? option : option.name;
          const isSelected = selected === value;
          const showResult = lastResult && selected !== null;
          const isCorrect = showResult && value === lastResult.correct_answer?.toLowerCase();
          const isWrong = showResult && isSelected && !lastResult.correct;

          let bgColor = "var(--bg-card)";
          let borderColorOpt = "var(--border)";
          let textColor = "var(--text-primary)";

          if (isCorrect) {
            bgColor = "rgba(74, 222, 128, 0.15)";
            borderColorOpt = "var(--accent)";
            textColor = "var(--accent)";
          } else if (isWrong) {
            bgColor = "rgba(239, 68, 68, 0.15)";
            borderColorOpt = "var(--danger)";
            textColor = "var(--danger)";
          } else if (isSelected) {
            bgColor = "var(--accent-muted)";
            borderColorOpt = "var(--accent)";
          }

          return (
            <button
              key={idx}
              onClick={() => handleAnswer(value)}
              disabled={selected !== null || timeLeft <= 0}
              className="p-4 rounded-xl border text-center transition-all duration-200 cursor-pointer"
              style={{ backgroundColor: bgColor, borderColor: borderColorOpt, color: textColor }}
            >
              <span className="font-medium text-sm">{label}</span>
            </button>
          );
        })}
      </div>

      {/* Timeout feedback */}
      {timeLeft <= 0 && !lastResult && (
        <div className="mt-6 text-center animate-fade-in">
          <div
            className="inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-medium"
            style={{ backgroundColor: "rgba(239, 68, 68, 0.15)", color: "var(--danger)" }}
          >
            ⏱️ Time&apos;s up!
          </div>
        </div>
      )}

      {/* Result feedback */}
      {lastResult && (
        <div className="mt-6 text-center animate-fade-in">
          <div
            className="inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-medium"
            style={{
              backgroundColor: lastResult.correct ? "rgba(74, 222, 128, 0.15)" : "rgba(239, 68, 68, 0.15)",
              color: lastResult.correct ? "var(--accent)" : "var(--danger)",
            }}
          >
            {lastResult.correct ? "✓ Correct!" : "✗ Wrong"}
            <span style={{ color: lastResult.score_delta >= 0 ? "var(--accent)" : "var(--danger)" }}>
              {lastResult.score_delta >= 0 ? "+" : ""}{lastResult.score_delta} pts
            </span>
          </div>
        </div>
      )}
    </div>
  );
}
