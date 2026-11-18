import { getDictionary, getLocale } from "@/i18n";

export default async function PrivacyPage() {
  const locale = await getLocale();
  const t = getDictionary(locale);

  return (
    <main className="min-h-dvh bg-bg text-ink p-marginPage">
      <div className="max-w-2xl mx-auto">
        <h1 className="font-display text-stepLead text-ink mb-gapSection">
          Chính sách bảo mật
        </h1>
        <p className="text-stepSmall text-mutedLight mb-gapSection">
          Bản chính sách tạm thời. Nội dung chính thức sẽ được cập nhật sau khi rà soát pháp lý (DEBT-018).
        </p>
        <section className="space-y-gapSection text-stepSmall text-ink">
          <p>
            pricehub thu thập email và dữ liệu sử dụng cần thiết để vận hành dịch vụ. Dữ liệu không được bán
            cho bên thứ ba.
          </p>
          <p>
            Phiên đăng nhập được lưu trong cookie httpOnly, secure, SameSite. Bạn có thể đăng xuất bất cứ lúc nào.
          </p>
          <p>
            Để yêu cầu xóa dữ liệu, liên hệ qua email hỗ trợ.
          </p>
        </section>
        <p className="mt-gapSection text-stepSmall">
          <a href="/login" className="underline">Quay lại đăng nhập</a>
        </p>
      </div>
    </main>
  );
}
