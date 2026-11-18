"use client";

import { useState, useRef } from "react";
import { submitConsent } from "./actions";
import type { Dictionary } from "@/i18n";

type Props = {
  locale: "vi" | "en";
  t: Dictionary;
  showConsentStep: boolean;
};

export default function LoginForm({ t, showConsentStep }: Props) {
  const [consentChecked, setConsentChecked] = useState(false);
  const [email, setEmail] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const composing = useRef(false);

  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key !== "Enter") return;
    if (composing.current) {
      // IME composition in progress (Vietnamese Telex/VNI): do not submit.
      e.preventDefault();
      return;
    }
    e.preventDefault();
    void handleSubmit();
  };

  async function handleSubmit() {
    if (!consentChecked || submitting) return;
    setSubmitting(true);
    try {
      await submitConsent();
    } finally {
      setSubmitting(false);
    }
  }

  if (showConsentStep) {
    return (
      <section className="rounded border border-ink/20 bg-surface p-gapSection">
        <h1 className="font-display text-stepLead text-ink mb-gapFeatureBand">
          Chấp nhận điều khoản
        </h1>
        <p className="text-stepSmall text-mutedLight mb-gapSection">
          Bạn cần chấp nhận điều khoản sử dụng và chính sách bảo mật trước khi tiếp tục.
        </p>
        <label className="flex items-start gap-gapSection text-stepSmall text-ink mb-gapSection">
          <input
            type="checkbox"
            checked={consentChecked}
            onChange={(e) => setConsentChecked(e.target.checked)}
            className="mt-1 size-4"
          />
          <span>
            Tôi đã đọc và đồng ý với{" "}
            <a href="/terms" className="underline">điều khoản sử dụng</a> và{" "}
            <a href="/privacy" className="underline">chính sách bảo mật</a>.
          </span>
        </label>
        <label className="block text-stepSmall text-ink mb-gapSection">
          Xác nhận email
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            onKeyDown={handleKeyDown}
            onCompositionStart={() => {
              composing.current = true;
            }}
            onCompositionEnd={() => {
              composing.current = false;
            }}
            className="mt-1 w-full rounded border border-ink/20 bg-bg px-gapSection py-gapFeatureBand text-stepSmall text-ink"
            placeholder="you@example.com"
          />
        </label>
        <button
          type="button"
          onClick={() => void handleSubmit()}
          disabled={!consentChecked || submitting}
          className="w-full rounded bg-ink text-bg px-gapSection py-gapFeatureBand text-stepSmall disabled:opacity-50"
        >
          {submitting ? "Đang xử lý..." : "Tiếp tục"}
        </button>
      </section>
    );
  }

  return (
    <section className="rounded border border-ink/20 bg-surface p-gapSection">
      <h1 className="font-display text-stepLead text-ink mb-gapFeatureBand">
        Đăng nhập
      </h1>
      <p className="text-stepSmall text-mutedLight mb-gapSection">
        Đăng nhập bằng tài khoản Google để tiếp tục.
      </p>
      <label className="flex items-start gap-gapSection text-stepSmall text-ink mb-gapSection">
        <input
          type="checkbox"
          checked={consentChecked}
          onChange={(e) => setConsentChecked(e.target.checked)}
          className="mt-1 size-4"
        />
        <span>
          Tôi đồng ý với{" "}
          <a href="/terms" className="underline">điều khoản sử dụng</a> và{" "}
          <a href="/privacy" className="underline">chính sách bảo mật</a>.
        </span>
      </label>
      <a
        href="/v1/auth/login"
        aria-disabled={!consentChecked}
        className={
          consentChecked
            ? "block w-full text-center rounded bg-ink text-bg px-gapSection py-gapFeatureBand text-stepSmall"
            : "block w-full text-center rounded border border-ink/20 text-mutedLight px-gapSection py-gapFeatureBand text-stepSmall pointer-events-none"
        }
      >
        Đăng nhập với Google
      </a>

      <div className="mt-gapSection border-t border-ink/20 pt-gapSection">
        <p className="text-stepSmall text-mutedLight mb-gapFeatureBand">
          Dữ liệu mẫu, cập nhật mỗi giây từ feed-001.
        </p>
        <ul className="font-mono text-stepSmall text-ink space-y-1">
          <li>XAUUSD 3,021.08 / 3,021.12</li>
          <li>BTCUSD 97,412.50 / 97,413.10</li>
        </ul>
      </div>
    </section>
  );
}
