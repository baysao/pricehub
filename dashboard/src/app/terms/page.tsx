import { getDictionary, getLocale } from "@/i18n";

export default async function TermsPage() {
  const locale = await getLocale();
  const t = getDictionary(locale);

  return (
    <main className="min-h-dvh bg-bg text-ink p-marginPage">
      <div className="max-w-2xl mx-auto">
        <h1 className="font-display text-stepLead text-ink mb-gapSection">
          Điều khoản sử dụng
        </h1>
        <p className="text-stepSmall text-mutedLight mb-gapSection">
          Bản điều khoản tạm thời. Nội dung chính thức sẽ được cập nhật sau khi rà soát pháp lý (DEBT-018).
        </p>
        <section className="space-y-gapSection text-stepSmall text-ink">
          <p>
            pricehub cung cấp dữ liệu giá thị trường cho mục đích tham khảo. Người dùng chịu trách nhiệm
            với mọi quyết định giao dịch dựa trên dữ liệu này.
          </p>
          <p>
            Không được sử dụng dịch vụ cho mục đích trái pháp luật hoặc lạm dụng hệ thống. pricehub có quyền
            tạm dừng tài khoản vi phạm.
          </p>
          <p>
            Dịch vụ được cung cấp "nguyên trạng"; pricehub không bảo đảm tính liên tục hoặc chính xác tuyệt đối
            của dữ liệu.
          </p>
        </section>
        <p className="mt-gapSection text-stepSmall">
          <a href="/login" className="underline">Quay lại đăng nhập</a>
        </p>
      </div>
    </main>
  );
}
