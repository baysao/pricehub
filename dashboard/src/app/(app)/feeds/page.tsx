import { getLocale } from "@/i18n";
import fixture from "../../../../tests/fixtures/workspace.json";

export default async function FeedsPage() {
  const locale = await getLocale();
  const feeds = fixture.feeds;

  return (
    <div className="space-y-gapSection">
      <h1 className="font-display text-stepLead text-ink">Feeds</h1>

      <section className="space-y-gapSection" aria-label="Danh sách feeds">
        {Object.entries(feeds).map(([id, f]) => (
          <article
            key={id}
            className="rounded border border-ink/20 bg-surface p-gapSection"
            aria-labelledby={`${id}-id`}
          >
            <div className="flex items-baseline justify-between gap-gapFeatureBand mb-gapFeatureBand">
              <div>
                <span className="font-mono text-stepBody text-ink" id={`${id}-id`}>
                  {id}
                </span>
                <p className="text-stepSmall text-mutedLight">
                  gen {f.route_generation} · poll {f.poll_interval_ms / 1000}s
                </p>
              </div>
              <span className="text-stepSmall text-ink">
                {f.collector === "connected" ? "trực tiếp" : "mất kết nối"}
              </span>
            </div>
            <div className="flex flex-wrap gap-gapFeatureBand mb-gapFeatureBand">
              <span className="rounded border border-ink/20 px-gapSection py-1 text-stepSmall font-mono text-ink">
                {f.symbol}
              </span>
            </div>
            <p className="text-stepSmall text-mutedLight mb-gapFeatureBand">
              Siêu dữ liệu:{" "}
              {f.symbol === "XAUUSD" ? "đã xác minh" : "chưa xác minh"}
            </p>
            <p className="text-stepSmall text-mutedLight italic">
              gen tăng +1 khi máy nguồn đổi
            </p>
            <details className="mt-gapFeatureBand">
              <summary className="text-stepSmall text-ink cursor-pointer">
                Xem chi tiết
              </summary>
              <dl className="grid grid-cols-2 gap-gapFeatureBand mt-gapFeatureBand text-stepSmall">
                <div>
                  <dt className="text-mutedLight">Endpoint</dt>
                  <dd className="font-mono text-ink">/v1/feeds/{id}/quotes</dd>
                </div>
                <div>
                  <dt className="text-mutedLight">Trễ trung bình (24h)</dt>
                  <dd className="text-ink">{f.last_heartbeat_ms}ms</dd>
                </div>
                <div>
                  <dt className="text-mutedLight">Số symbol</dt>
                  <dd className="text-ink">2</dd>
                </div>
                <div>
                  <dt className="text-mutedLight">Thế hệ hiện tại</dt>
                  <dd className="text-ink">gen {f.route_generation}</dd>
                </div>
              </dl>
              <p className="text-stepSmall text-mutedLight mt-gapFeatureBand">
                {f.collector === "connected"
                  ? "Cả hai symbol đều nhận giá mỗi giây."
                  : "Máy nguồn đang chờ xác minh lại."}
              </p>
            </details>
          </article>
        ))}
      </section>
    </div>
  );
}
