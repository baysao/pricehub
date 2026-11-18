import { getLocale } from "@/i18n";
import { formatVnd } from "@/lib/format";
import fixture from "../../../../tests/fixtures/workspace.json";

export default async function BillingPage() {
  const locale = await getLocale();
  const ws = fixture.workspace;
  const billing = fixture.billing;
  const ap = billing.awaiting_payment;

  return (
    <div className="space-y-gapSection">
      <h1 className="font-display text-stepLead text-ink">Thanh toán</h1>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-gapSection">
        {/* plan card */}
        <section className="rounded border border-ink/20 bg-surface p-gapSection">
          <h2 className="font-display text-stepBody text-ink mb-gapFeatureBand">
            Gói dịch vụ
          </h2>
          <p className="font-display text-stepLead text-ink mb-gapFeatureBand">
            Gói Flat
          </p>
          <p className="font-mono text-stepLead text-ink mb-gapFeatureBand">
            {formatVnd(billing.plan_price_minor)}
            <span className="text-stepSmall text-mutedLight"> mỗi tháng</span>
          </p>
          <p className="text-stepSmall text-mutedLight mb-gapFeatureBand">
            tất cả feeds
          </p>
          <div className="flex items-center gap-gapFeatureBand mb-gapSection">
            <span className="size-2 rounded-full bg-gold" aria-hidden="true" />
            <span className="text-stepSmall text-ink">
              {ws.state === "trialing" ? "đang dùng thử" : ws.state}
            </span>
          </div>
          <div className="flex items-baseline justify-between gap-gapFeatureBand">
            <span className="text-stepSmall text-ink">
              Dùng thử đến{" "}
              <span className="font-mono">{ws.trial_end.slice(0, 10)}</span> (còn{" "}
              {ws.trial_days_left} ngày)
            </span>
            <button
              type="button"
              className="rounded bg-gold text-ink px-gapSection py-gapFeatureBand text-stepSmall"
            >
              Gia hạn ngay
            </button>
          </div>
        </section>

        {/* checkout panel */}
        <section className="rounded border border-ink/20 bg-surface p-gapSection">
          <h2 className="font-display text-stepBody text-ink mb-gapFeatureBand">
            Thanh toán qua VietQR
          </h2>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-gapSection">
            <div className="flex items-center justify-center rounded border border-ink/20 bg-bg p-gapFeatureBand min-h-[12rem]">
              <span className="text-stepSmall text-mutedLight">
                Mã QR (render URL)
              </span>
            </div>
            <div className="space-y-gapFeatureBand">
              <p className="font-mono text-stepLead text-ink">
                {formatVnd(ap.amount_minor)}
              </p>
              <div className="flex items-center gap-gapFeatureBand">
                <code className="font-mono text-stepSmall text-ink">
                  {ap.order_code}
                </code>
                <button
                  type="button"
                  className="rounded border border-ink/20 px-gapSection py-1 text-stepSmall text-ink"
                >
                  Sao chép
                </button>
              </div>
              <div className="flex items-baseline gap-gapFeatureBand">
                <span className="font-mono text-stepBody text-ink">
                  {ap.countdown_display}
                </span>
                <span className="text-stepSmall text-mutedLight">
                  thời gian còn lại
                </span>
              </div>
              <p className="text-stepSmall text-ink">
                Đang chờ thanh toán, kiểm tra sau mỗi 3-5 giây
              </p>
              <p className="text-stepSmall text-mutedLight">
                Thanh toán được xác nhận qua webhook SePay, bằng chứng duy nhất.
              </p>
            </div>
          </div>
        </section>
      </div>

      {/* invoices */}
      <section className="rounded border border-ink/20 bg-surface overflow-x-auto">
        <h2 className="font-display text-stepBody text-ink p-gapSection pb-0">
          Hóa đơn
        </h2>
        <table className="w-full text-stepSmall">
          <thead>
            <tr className="border-b border-ink/20">
              <th className="text-left p-gapFeatureBand text-mutedLight">Mã hóa đơn</th>
              <th className="text-left p-gapFeatureBand text-mutedLight">Kỳ</th>
              <th className="text-right p-gapFeatureBand text-mutedLight">Số tiền</th>
              <th className="text-left p-gapFeatureBand text-mutedLight">Trạng thái</th>
              <th className="text-right p-gapFeatureBand text-mutedLight">Tải PDF</th>
            </tr>
          </thead>
          <tbody>
            {billing.invoices.length === 0 ? (
              <tr>
                <td
                  colSpan={5}
                  className="p-gapSection text-center text-mutedLight"
                >
                  Chưa có hóa đơn nào. Hóa đơn sẽ xuất hiện sau lần thanh toán đầu tiên.
                </td>
              </tr>
            ) : (
              billing.invoices.map((inv: { id: string; period: string; amount_minor: number; status: string }) => (
                <tr key={inv.id} className="border-b border-ink/10">
                  <td className="p-gapFeatureBand font-mono text-ink">{inv.id}</td>
                  <td className="p-gapFeatureBand text-ink">{inv.period}</td>
                  <td className="p-gapFeatureBand text-right font-mono text-ink">
                    {formatVnd(inv.amount_minor)}
                  </td>
                  <td className="p-gapFeatureBand text-ink">{inv.status}</td>
                  <td className="p-gapFeatureBand text-right">
                    <button type="button" className="text-ink underline">
                      Tải
                    </button>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </section>
    </div>
  );
}
