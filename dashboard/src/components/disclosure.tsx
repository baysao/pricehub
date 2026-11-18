"use client";

import { useState } from "react";

const ITEMS = [
  { id: "route_generation", label: "Route generation", body: "Tăng +1 khi máy nguồn thay đổi (kể cả failover cùng máy)." },
  { id: "operator_reset", label: "Operator reset", body: "Nhảy epoch khi operator reset." },
  { id: "stale", label: "Stale", body: "Dữ liệu cũ hơn ngưỡng." },
  { id: "collector_silent", label: "Collector silent", body: "Mất kết nối collector." },
  { id: "rate_limit", label: "Rate limit", body: "Giới hạn tần suất mỗi khóa." },
  { id: "trial", label: "Trial", body: "Đang dùng thử." },
  { id: "past_due", label: "Past due", body: "Quá hạn thanh toán." },
  { id: "qr_expired", label: "QR expired", body: "Mã QR đã hết hạn." },
  { id: "unused_key", label: "Unused key", body: "Khóa không dùng 30 ngày." },
  { id: "reconcile", label: "Reconcile", body: "Đối soát đang chờ." },
  { id: "feed_health", label: "Feed health", body: "Sức khỏe feed (heartbeat, collector)." },
];

export default function Disclosure() {
  const [open, setOpen] = useState(false);

  return (
    <div className="rounded border border-ink/20 bg-surface p-gapSection">
      <button
        type="button"
        onClick={() => setOpen(!open)}
        className="text-stepSmall text-ink"
        aria-expanded={open}
      >
        Giải thích thuật ngữ {open ? "-" : "+"}
      </button>
      {open && (
        <dl className="mt-gapFeatureBand space-y-gapFeatureBand text-stepSmall">
          {ITEMS.map((item) => (
            <div key={item.id}>
              <dt className="font-mono text-ink" data-disclosure={item.id}>
                {item.label}
              </dt>
              <dd className="text-mutedLight">{item.body}</dd>
            </div>
          ))}
        </dl>
      )}
    </div>
  );
}
