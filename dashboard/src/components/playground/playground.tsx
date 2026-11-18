"use client";

import { useState } from "react";

const STATES = ["idle", "connecting", "streaming", "rate_limited", "expired", "error"] as const;
type State = (typeof STATES)[number];

export default function Playground() {
  const [state, setState] = useState<State>("idle");
  const [token] = useState("session-minted");

  return (
    <section className="rounded border border-ink/20 bg-surface p-gapSection">
      <h2 className="font-display text-stepBody text-ink mb-gapFeatureBand">
        Playground
      </h2>
      <p className="text-stepSmall text-mutedLight mb-gapSection">
        Token: {token} (session cap bounds the stream)
      </p>
      <div className="flex flex-wrap gap-gapFeatureBand mb-gapSection">
        {STATES.map((s) => (
          <button
            key={s}
            type="button"
            onClick={() => setState(s)}
            className={
              state === s
                ? "rounded bg-ink text-bg px-gapSection py-gapFeatureBand text-stepSmall"
                : "rounded border border-ink/20 text-ink px-gapSection py-gapFeatureBand text-stepSmall"
            }
          >
            {s}
          </button>
        ))}
      </div>
      <div
        className="rounded border border-ink/20 bg-bg p-gapFeatureBand min-h-[6rem]"
        aria-live="polite"
      >
        {state === "idle" && <p className="text-stepSmall text-mutedLight">Chưa kết nối.</p>}
        {state === "connecting" && <p className="text-stepSmall text-ink">Đang kết nối...</p>}
        {state === "streaming" && (
          <p className="font-mono text-stepSmall text-ink">XAUUSD 3,021.08 / 3,021.12</p>
        )}
        {state === "rate_limited" && (
          <p className="text-stepSmall text-ink">Đã đạt giới hạn tốc độ. Thử lại sau.</p>
        )}
        {state === "expired" && (
          <p className="text-stepSmall text-ink">Phiên đã hết hạn. Tạo token mới.</p>
        )}
        {state === "error" && (
          <p className="text-stepSmall text-ink">Lỗi kết nối. Thử lại.</p>
        )}
      </div>
    </section>
  );
}
