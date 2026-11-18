"use client";

import { useState } from "react";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL ?? "";

export default function ConsentPage() {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");

  async function accept() {
    setPending(true);
    setError("");
    try {
      const res = await fetch(`${API_BASE}/v1/me/consent`, {
        method: "POST",
        credentials: "include",
        headers: { "content-type": "application/json" },
      });
      if (!res.ok) throw new Error("consent failed");
      window.location.href = "/";
    } catch {
      setError("Không thể ghi nhận đồng ý. Thử lại.");
      setPending(false);
    }
  }

  return (
    <div>
      <h1 className="font-display text-stepHead">Đồng ý điều khoản</h1>
      <p className="text-stepBody text-mutedLight mt-2">
        Để tiếp tục, bạn cần đồng ý với Điều khoản dịch vụ và Chính sách quyền riêng tư.
      </p>
      <button
        type="button"
        onClick={accept}
        disabled={pending}
        className="mt-6 w-full bg-ink text-bg rounded-2xl font-medium text-stepBody px-6 py-4 disabled:opacity-40"
      >
        {pending ? "Đang ghi nhận..." : "Tôi đồng ý và tiếp tục"}
      </button>
      {error ? (
        <p className="mt-4 text-stepSmall text-mutedLight" role="status" aria-live="polite">
          {error}
        </p>
      ) : null}
    </div>
  );
}
