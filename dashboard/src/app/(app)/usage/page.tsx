import { getLocale } from "@/i18n";
import { formatCalls } from "@/lib/format";
import fixture from "../../../../tests/fixtures/workspace.json";

export default async function UsagePage() {
  const locale = await getLocale();
  const rl = fixture.rate_limit;
  const keys = fixture.calls.keys;
  const firstPeriod = fixture.period.first_period;

  return (
    <div className="space-y-gapSection">
      <h1 className="font-display text-stepLead text-ink">Sử dụng</h1>

      {/* rate limit + 429 */}
      <section className="rounded border border-ink/20 bg-surface p-gapSection">
        <h2 className="font-display text-stepBody text-ink mb-gapFeatureBand">
          Giới hạn tần suất
        </h2>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-gapSection">
          <div>
            <p className="text-stepSmall text-mutedLight">Giới hạn mỗi khóa API</p>
            <p className="font-mono text-stepLead text-ink">
              {formatCalls(rl.limit, locale)}{" "}
              <span className="text-stepSmall text-mutedLight">
                yêu cầu / {rl.window}
              </span>
            </p>
            <progress
              value={0}
              max={rl.limit}
              className="w-full mt-gapFeatureBand"
              aria-label="Mức sử dụng"
            />
          </div>
          <div>
            <p className="text-stepSmall text-mutedLight">
              Phản hồi 429 trong 24 giờ qua
            </p>
            <p className="font-mono text-stepLead text-ink">
              {rl.rate429_last_24h}
            </p>
            <p className="text-stepSmall text-mutedLight">
              0 lượt bị chặn, không cần hành động
            </p>
          </div>
        </div>
      </section>

      {/* per-key table */}
      <section className="rounded border border-ink/20 bg-surface overflow-x-auto">
        <h2 className="font-display text-stepBody text-ink p-gapSection pb-0">
          Sử dụng theo khóa
        </h2>
        <table className="w-full text-stepSmall">
          <thead>
            <tr className="border-b border-ink/20">
              <th className="text-left p-gapFeatureBand text-mutedLight">Tên khóa</th>
              <th className="text-right p-gapFeatureBand text-mutedLight">Lượt gọi kỳ trước</th>
              <th className="text-right p-gapFeatureBand text-mutedLight">Lượt gọi kỳ này</th>
              <th className="text-left p-gapFeatureBand text-mutedLight">Thay đổi</th>
              <th className="text-left p-gapFeatureBand text-mutedLight">Trạng thái</th>
            </tr>
          </thead>
          <tbody>
            {Object.entries(keys).map(([id, k]) => (
              <tr key={id} className="border-b border-ink/10">
                <td className="p-gapFeatureBand text-ink">{k.label}</td>
                <td className="p-gapFeatureBand text-right font-mono text-mutedLight">
                  {firstPeriod ? "Kỳ đầu tiên" : formatCalls(0, locale)}
                </td>
                <td className="p-gapFeatureBand text-right font-mono text-ink">
                  {formatCalls(k.calls, locale)}
                </td>
                <td className="p-gapFeatureBand text-mutedLight">
                  {firstPeriod ? "Kỳ đầu tiên" : "n/a"}
                </td>
                <td className="p-gapFeatureBand">
                  <span className="inline-flex items-center gap-1 text-ink">
                    <span className="size-2 rounded-full bg-gold" aria-hidden="true" />
                    {k.status === "active" ? "hoạt động" : "đã thu hồi"}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>

      <p className="text-stepSmall text-mutedLight">
        Đếm theo lượt gọi (một yêu cầu = một lượt).
      </p>

      {/* pending contract amendment slots */}
      <section className="rounded border border-dashed border-ink/20 bg-surface p-gapSection">
        <p className="text-stepSmall text-mutedLight">
          Kỳ trước và số phản hồi 429 chi tiết: chờ amendment hợp đồng (DEBT-017(b)).
        </p>
      </section>
    </div>
  );
}
