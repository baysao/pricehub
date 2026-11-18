import { getDictionary, getLocale } from "@/i18n";
import Playground from "@/components/playground/playground";
import { formatCalls, formatPrice, formatVnd, formatAgeMs } from "@/lib/format";
import fixture from "../../../tests/fixtures/workspace.json";

export default async function OverviewPage() {
  const locale = await getLocale();
  const t = getDictionary(locale);

  const calls = fixture.calls.this_period_total;
  const prodKey = fixture.calls.keys.key_prod;
  const feedCount = Object.keys(fixture.feeds).length;
  const liveFeeds = Object.values(fixture.feeds).filter((f) => f.collector === "connected").length;
  const planPrice = fixture.billing.plan_price_minor;

  return (
    <div className="space-y-gapSection">
      <h1 className="font-display text-stepLead text-ink">Tổng quan</h1>

      {/* trial banner */}
      <section className="rounded border border-ink/20 bg-surface p-gapSection flex items-center justify-between gap-gapFeatureBand">
        <p className="text-stepSmall text-ink">
          Dùng thử còn {fixture.workspace.trial_days_left} ngày, tất cả feeds đã mở
        </p>
        <button
          type="button"
          className="rounded bg-gold text-ink px-gapSection py-gapFeatureBand text-stepSmall"
        >
          Nâng cấp
        </button>
      </section>

      {/* KPI band */}
      <section className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-gapSection">
        <div className="rounded border border-ink/20 bg-surface p-gapSection">
          <p className="text-stepSmall text-mutedLight">Lượt gọi tháng này</p>
          <p className="font-mono text-stepLead text-ink">{formatCalls(calls, locale)}</p>
          <p className="text-stepSmall text-mutedLight">cập nhật 2 phút trước</p>
        </div>
        <div className="rounded border border-ink/20 bg-surface p-gapSection">
          <p className="text-stepSmall text-mutedLight">Khóa dùng gần nhất</p>
          <p className="font-mono text-stepLead text-ink">{prodKey.last_used_at.slice(11, 16)}</p>
          <p className="text-stepSmall text-mutedLight">production-key hôm nay</p>
        </div>
        <div className="rounded border border-ink/20 bg-surface p-gapSection">
          <p className="text-stepSmall text-mutedLight">Feeds đang sống</p>
          <p className="font-mono text-stepLead text-ink">
            {liveFeeds}/{feedCount}
          </p>
          <p className="text-stepSmall text-mutedLight">trực tiếp</p>
        </div>
        <div className="rounded border border-ink/20 bg-surface p-gapSection">
          <p className="text-stepSmall text-mutedLight">Gói</p>
          <p className="font-mono text-stepLead text-ink">{formatVnd(planPrice)}</p>
          <p className="text-stepSmall text-mutedLight">mỗi tháng</p>
        </div>
      </section>

      {/* lower panels */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-gapSection">
        <section className="rounded border border-ink/20 bg-surface p-gapSection">
          <h2 className="font-display text-stepBody text-ink mb-gapFeatureBand">
            Bắt đầu nhanh
          </h2>
          <div className="rounded border border-ink/20 bg-bg p-gapFeatureBand mb-gapFeatureBand">
            <span className="text-stepSmall text-mutedLight">GET</span>{" "}
            <code className="font-mono text-stepSmall text-ink">
              /v1/quotes/latest?symbols=XAUUSD
            </code>
          </div>
          <pre className="font-mono text-stepSmall text-ink bg-bg rounded p-gapFeatureBand overflow-x-auto">
            {`curl -s "https://api.pricehub.vn/v1/quotes/latest?symbols=XAUUSD" \\\n  -H "Authorization: Bearer ph_live_9f3Kx7Qm" \\\n  -H "Accept: application/json"`}
          </pre>
        </section>

        <section className="rounded border border-ink/20 bg-surface p-gapSection">
          <h2 className="font-display text-stepBody text-ink mb-gapFeatureBand">
            Báo giá trực tiếp
          </h2>
          <p className="text-stepSmall text-mutedLight mb-gapFeatureBand">
            Dữ liệu mẫu, cập nhật mỗi giây từ feed-001.
          </p>
          <div className="space-y-gapFeatureBand">
            <div className="flex items-baseline justify-between">
              <span className="font-mono text-stepSmall text-ink">XAUUSD</span>
              <span className="font-mono text-stepBody text-ink">
                {formatPrice(fixture.prices.XAUUSD.bid)} / {formatPrice(fixture.prices.XAUUSD.ask)}
              </span>
            </div>
            <div className="flex items-baseline justify-between">
              <span className="font-mono text-stepSmall text-ink">BTCUSD</span>
              <span className="font-mono text-stepBody text-ink">
                {formatPrice(fixture.prices.BTCUSD.bid)} / {formatPrice(fixture.prices.BTCUSD.ask)}
              </span>
            </div>
            <p className="text-stepSmall text-mutedLight">
              Tuổi dữ liệu: {formatAgeMs(fixture.feeds["feed-001"].quote_age_ms, locale)}
            </p>
          </div>
        </section>
      </div>

      <Playground />
    </div>
  );
}
