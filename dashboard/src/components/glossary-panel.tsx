import { useState } from "react";

export default function GlossaryPanel() {
  const [open, setOpen] = useState(false);

  return (
    <div className="rounded border border-ink/20 bg-surface p-gapSection">
      <button
        type="button"
        onClick={() => setOpen(!open)}
        className="text-stepSmall text-ink"
        aria-expanded={open}
      >
        Bảng thuật ngữ {open ? "-" : "+"}:
      </button>
      {open && (
        <dl className="mt-gapFeatureBand space-y-gapFeatureBand text-stepSmall">
          <div>
            <dt className="font-mono text-ink">route_generation</dt>
            <dd className="text-mutedLight">
              Tăng +1 khi máy nguồn thay đổi (kể cả failover cùng máy).
            </dd>
          </div>
          <div>
            <dt className="font-mono text-ink">operator_reset</dt>
            <dd className="text-mutedLight">Nhảy epoch khi operator reset.</dd>
          </div>
          <div>
            <dt className="font-mono text-ink">stale</dt>
            <dd className="text-mutedLight">Dữ liệu cũ hơn ngưỡng.</dd>
          </div>
        </dl>
      )}
    </div>
  );
}
