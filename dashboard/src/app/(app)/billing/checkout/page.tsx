"use client";

import { useState, useEffect, useRef } from "react";

type CheckoutState = "idle" | "creating" | "pending" | "paid" | "expired" | "failed";

export default function CheckoutPage() {
  const [state, setState] = useState<CheckoutState>("idle");
  const [orderCode] = useState("PH1-20261117-7F21");
  const [countdown, setCountdown] = useState(872); // 14:32 in seconds
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null);

  useEffect(() => {
    if (state !== "pending") return;
    timerRef.current = setInterval(() => {
      setCountdown((c) => {
        if (c <= 1) {
          setState("expired");
          if (timerRef.current) clearInterval(timerRef.current);
          return 0;
        }
        return c - 1;
      });
    }, 1000);
    return () => {
      if (timerRef.current) clearInterval(timerRef.current);
    };
  }, [state]);

  const minutes = Math.floor(countdown / 60);
  const seconds = countdown % 60;
  const countdownLabel = `${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}`;

  return (
    <div className="space-y-gapSection">
      <h1 className="font-display text-stepLead text-ink">Thanh toán qua VietQR</h1>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-gapSection">
        <div className="flex items-center justify-center rounded border border-ink/20 bg-bg p-gapSection min-h-[16rem]">
          <span className="text-stepSmall text-mutedLight">Mã QR (render URL)</span>
        </div>

        <div className="space-y-gapFeatureBand">
          <p className="font-mono text-stepLead text-ink">750.000₫</p>
          <div className="flex items-center gap-gapFeatureBand">
            <code className="font-mono text-stepSmall text-ink">{orderCode}</code>
            <button
              type="button"
              className="rounded border border-ink/20 px-gapSection py-1 text-stepSmall text-ink"
            >
              Sao chép
            </button>
          </div>
          <div className="flex items-baseline gap-gapFeatureBand">
            <span className="font-mono text-stepBody text-ink">{countdownLabel}</span>
            <span className="text-stepSmall text-mutedLight">thời gian còn lại</span>
          </div>

          {state === "idle" && (
            <button
              type="button"
              onClick={() => setState("pending")}
              className="w-full rounded bg-gold text-ink px-gapSection py-gapFeatureBand text-stepSmall"
            >
              Bắt đầu thanh toán
            </button>
          )}
          {state === "pending" && (
            <p className="text-stepSmall text-ink" aria-live="polite">
              Đang chờ thanh toán, kiểm tra sau mỗi 3-5 giây
            </p>
          )}
          {state === "paid" && (
            <p className="text-stepSmall text-ink" aria-live="polite">
              Thanh toán thành công.
            </p>
          )}
          {state === "expired" && (
            <p className="text-stepSmall text-ink" aria-live="polite">
              Mã QR đã hết hạn. Tạo mã mới.
            </p>
          )}
          {state === "failed" && (
            <p className="text-stepSmall text-ink" aria-live="polite">
              Không thể kiểm tra trạng thái. Thử lại.
            </p>
          )}
          <p className="text-stepSmall text-mutedLight">
            Thanh toán được xác nhận qua webhook SePay, bằng chứng duy nhất.
          </p>
        </div>
      </div>

      <p className="text-stepSmall text-mutedLight">
        Nếu thanh toán qua ứng dụng ngân hàng: mở ứng dụng, quét mã QR, nhập đúng số tiền và nội dung chuyển khoản.
      </p>
    </div>
  );
}
