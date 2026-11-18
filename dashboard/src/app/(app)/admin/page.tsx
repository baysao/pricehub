import { getLocale } from "@/i18n";

export default async function AdminPage() {
  const locale = await getLocale();

  return (
    <div className="space-y-gapSection">
      <h1 className="font-display text-stepLead text-ink">Quản trị</h1>

      <section className="rounded border border-ink/20 bg-surface p-gapSection">
        <h2 className="font-display text-stepBody text-ink mb-gapFeatureBand">
          Hàng đợi đối soát
        </h2>
        <p className="text-stepSmall text-mutedLight mb-gapFeatureBand">
          Chỉ dành cho operator staff. Hàng đợi needs_reconciliation.
        </p>
        <div className="rounded border border-ink/20 bg-bg p-gapFeatureBand">
          <p className="text-stepSmall text-mutedLight">
            Không có mục nào đang chờ. (pending/done/failed)
          </p>
        </div>
        <div className="flex gap-gapFeatureBand mt-gapFeatureBand">
          <button
            type="button"
            className="rounded border border-ink/20 px-gapSection py-gapFeatureBand text-stepSmall text-ink"
          >
            Giải quyết
          </button>
          <button
            type="button"
            className="rounded border border-ink/20 px-gapSection py-gapFeatureBand text-stepSmall text-ink"
          >
            Bỏ qua
          </button>
        </div>
      </section>

      <section className="rounded border border-ink/20 bg-surface p-gapSection">
        <h2 className="font-display text-stepBody text-ink mb-gapFeatureBand">
          Sức khỏe feed
        </h2>
        <p className="text-stepSmall text-mutedLight mb-gapFeatureBand">
          Tuổi heartbeat, trạng thái collector (từ admin route).
        </p>
        <ul className="space-y-gapFeatureBand text-stepSmall text-ink">
          <li>feed-001: trực tiếp, heartbeat 180 ms {/* ds-allow-hardcode */}</li>
          <li>feed-002: mất kết nối, heartbeat 1.240 ms {/* ds-allow-hardcode */}</li>
        </ul>
      </section>
    </div>
  );
}
