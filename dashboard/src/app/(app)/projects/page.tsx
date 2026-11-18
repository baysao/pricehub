import { getLocale } from "@/i18n";
import fixture from "../../../../tests/fixtures/workspace.json";

export default async function KeysPage() {
  const locale = await getLocale();
  const keys = fixture.calls.keys;

  return (
    <div className="space-y-gapSection">
      <div className="flex items-baseline justify-between gap-gapFeatureBand">
        <h1 className="font-display text-stepLead text-ink">API keys</h1>
        <button
          type="button"
          className="rounded bg-gold text-ink px-gapSection py-gapFeatureBand text-stepSmall"
        >
          Tạo khóa mới
        </button>
      </div>

      <section className="rounded border border-ink/20 bg-surface overflow-x-auto">
        <table className="w-full text-stepSmall">
          <thead>
            <tr className="border-b border-ink/20">
              <th className="text-left p-gapFeatureBand text-mutedLight">Tên</th>
              <th className="text-left p-gapFeatureBand text-mutedLight">Khóa</th>
              <th className="text-left p-gapFeatureBand text-mutedLight">Trạng thái</th>
              <th className="text-left p-gapFeatureBand text-mutedLight">Dùng gần nhất</th>
              <th className="text-right p-gapFeatureBand text-mutedLight">Hành động</th>
            </tr>
          </thead>
          <tbody>
            {Object.entries(keys).map(([id, k]) => (
              <tr key={id} className="border-b border-ink/10">
                <td className="p-gapFeatureBand text-ink">{k.label}</td>
                <td className="p-gapFeatureBand font-mono text-mutedLight">
                  {id === "key_prod" ? "ph_live_9f3…••••" : "ph_test_2a8…••••"}
                </td>
                <td className="p-gapFeatureBand">
                  <span className="inline-flex items-center gap-1 text-ink">
                    <span className="size-2 rounded-full bg-gold" aria-hidden="true" />
                    {k.status === "active" ? "hoạt động" : "đã thu hồi"}
                  </span>
                </td>
                <td className="p-gapFeatureBand font-mono text-ink">
                  {k.last_used_at.slice(0, 16).replace("T", " ")}
                </td>
                <td className="p-gapFeatureBand text-right">
                  <button
                    type="button"
                    className="rounded border border-ink/20 px-gapSection py-1 text-stepSmall text-ink"
                  >
                    Thu hồi
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>

      <p className="text-stepSmall text-mutedLight">
        Khóa không dùng trong 30 ngày sẽ được đánh dấu. Secret chỉ hiển thị một lần khi tạo.
      </p>
    </div>
  );
}
