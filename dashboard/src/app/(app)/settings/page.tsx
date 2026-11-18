import { getLocale } from "@/i18n";
import Disclosure from "@/components/disclosure";
import fixture from "../../../../tests/fixtures/workspace.json";

export default async function SettingsPage() {
  const locale = await getLocale();
  const members = fixture.workspace.members;

  return (
    <div className="space-y-gapSection">
      <h1 className="font-display text-stepLead text-ink">Cài đặt</h1>

      {/* members/roles */}
      <section className="rounded border border-ink/20 bg-surface p-gapSection">
        <h2 className="font-display text-stepBody text-ink mb-gapFeatureBand">
          Thành viên
        </h2>
        <table className="w-full text-stepSmall">
          <thead>
            <tr className="border-b border-ink/20">
              <th className="text-left p-gapFeatureBand text-mutedLight">Vai trò</th>
              <th className="text-left p-gapFeatureBand text-mutedLight">Số lượng</th>
            </tr>
          </thead>
          <tbody>
            {members.map((m, i) => (
              <tr key={i} className="border-b border-ink/10">
                <td className="p-gapFeatureBand text-ink">{m.role}</td>
                <td className="p-gapFeatureBand text-ink">1</td>
              </tr>
            ))}
          </tbody>
        </table>
        <p className="text-stepSmall text-mutedLight mt-gapFeatureBand">
          Mời thành viên, đổi vai trò, xóa thành viên (AuditEvent-backed server-side).
        </p>
      </section>

      {/* locale toggle */}
      <section className="rounded border border-ink/20 bg-surface p-gapSection">
        <h2 className="font-display text-stepBody text-ink mb-gapFeatureBand">
          Ngôn ngữ
        </h2>
        <p className="text-stepSmall text-mutedLight mb-gapFeatureBand">
          Chuyển đổi giữa tiếng Việt và tiếng Anh.
        </p>
        <form action="/api/locale" method="post" className="flex gap-gapFeatureBand">
          <button
            type="submit"
            name="locale"
            value="vi"
            className="rounded border border-ink/20 px-gapSection py-gapFeatureBand text-stepSmall text-ink"
          >
            Tiếng Việt
          </button>
          <button
            type="submit"
            name="locale"
            value="en"
            className="rounded border border-ink/20 px-gapSection py-gapFeatureBand text-stepSmall text-ink"
          >
            English
          </button>
        </form>
      </section>

      {/* account deletion */}
      <section className="rounded border border-ink/20 bg-surface p-gapSection">
        <h2 className="font-display text-stepBody text-ink mb-gapFeatureBand">
          Xóa tài khoản
        </h2>
        <p className="text-stepSmall text-mutedLight mb-gapFeatureBand">
          Không thể xóa tài khoản khi gói đang hoạt động hoặc quá hạn. Xem{" "}
          <a href="/billing" className="underline">thanh toán</a>.
        </p>
        <button
          type="button"
          className="rounded border border-ink/20 px-gapSection py-gapFeatureBand text-stepSmall text-mutedLight"
          disabled
        >
          Xóa tài khoản (bị chặn khi gói active/past_due)
        </button>
      </section>

      <Disclosure />
    </div>
  );
}
