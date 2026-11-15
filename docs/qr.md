Có thể triển khai **QR thanh toán chuyển khoản ngân hàng tự xác nhận** cho SaaS Việt Nam với chi phí gần như bằng 0 nếu bạn dùng **QR chuyển khoản VietQR + webhook biến động số dư** (ví dụ SePay), thay vì cổng thanh toán thu phí theo giao dịch. Khách quét QR, chuyển đúng số tiền/nội dung; hệ thống nhận webhook và tự mở khóa gói dịch vụ. [developer.sepay](https://developer.sepay.vn/vi)

## Chọn mô hình

| Mô hình | Chi phí nền tảng | Tự động xác nhận | Phù hợp |
|---|---|---|---|
| QR tĩnh chuyển khoản + nội dung đơn | Thường miễn phí | Không đáng tin nếu không có webhook | MVP rất nhỏ, cần đối soát thủ công |
| QR động VietQR + webhook ngân hàng | Thường miễn phí hoặc phí thấp | Có, gần thời gian thực | SaaS nhỏ/vừa, khuyến nghị |
| Cổng thanh toán VietQR Pro/API | Có phí thường niên và/hoặc phí giao dịch | Có, chuẩn hóa | SaaS cần quy mô, hóa đơn, đối soát mạnh |

NAPAS cho biết khách hàng được miễn phí khi thanh toán qua quét mã VietQR trên ứng dụng ngân hàng; đây là chi phí cho **người thanh toán**, không đồng nghĩa mọi dịch vụ kết nối/API cho doanh nghiệp đều miễn phí.  VietQR API có các gói phí theo năm và theo giao dịch (ví dụ 0,8% hoặc 1.600 VNĐ/giao dịch tùy gói), nên không phải lựa chọn “miễn phí” cho merchant. [napas.com](https://napas.com.vn/cam-nang-thanh-toan-so)

## Kiến trúc đề xuất

```text
Người dùng SaaS
   │ chọn gói / nạp tiền
   ▼
Backend tạo PaymentIntent (pending)
   │ gắn orderCode duy nhất + số tiền
   ▼
Sinh QR VietQR động
   │ hiển thị QR + đếm ngược + poll trạng thái
   ▼
Khách quét QR bằng app ngân hàng
   ▼
Tiền vào tài khoản ngân hàng
   ▼
SePay / VietQR gửi webhook
   ▼
Backend xác minh chữ ký/checksum, khớp amount + orderCode
   ▼
Đánh dấu paid (idempotent), kích hoạt subscription/credits
   ▼
Gửi email + ghi audit log + đối soát
```

SePay mô tả đúng luồng này: tạo đơn/QR, khách chuyển khoản, webhook phát hiện biến động số dư, hệ thống cập nhật đơn thành đã thanh toán. [developer.sepay](https://developer.sepay.vn/vi/cong-thanh-toan/gioi-thieu)

## Quy trình triển khai

1. **Đăng ký tài khoản nhận tiền**: dùng tài khoản ngân hàng cá nhân hoặc doanh nghiệp; kết nối với dịch vụ webhook như SePay. SePay cho phép đăng ký miễn phí, có sandbox để test trước khi production. [sepay](https://sepay.vn/cong-thanh-toan-truc-tuyen.html)

2. **Thiết kế bảng dữ liệu**:
   - `users`
   - `plans`: tên gói, giá, chu kỳ, quyền lợi
   - `subscriptions`: user, plan, bắt đầu/kết thúc, trạng thái
   - `payment_intents`: `id`, `user_id`, `amount`, `currency=VND`, `order_code`, `status`, `provider`, `expires_at`
   - `payment_events`: webhook raw payload, chữ ký, thời điểm, kết quả xử lý
   - `ledger_entries`: ghi nhận doanh thu, nạp credit, hoàn tiền

3. **Tạo payment intent khi khách mua gói**:
   - Sinh `order_code` không đoán được, ví dụ `SAAS-8f3k2m-20261115`.
   - Lưu số tiền chính xác, hạn thanh toán (khuyến nghị 15–30 phút).
   - Gọi API tạo QR hoặc dùng URL ảnh QR với `amount` và `description/order_code`.
   - SePay hỗ trợ sinh QR động chuẩn VietQR và webhook giao dịch; QR có thể điền sẵn số tài khoản, số tiền và nội dung chuyển khoản. [developer.sepay](https://developer.sepay.vn/vi/sepay-webhooks/tao-qr-va-form-thanh-toan)

4. **Hiển thị trang thanh toán**:
   - QR, số tiền, nội dung chuyển khoản, hướng dẫn copy.
   - Trạng thái: `pending`, `expired`, `paid`, `failed`, `refunded`.
   - Frontend polling mỗi 3–5 giây hoặc dùng WebSocket/SSE; nhưng **không coi kết quả polling là bằng chứng thanh toán cuối cùng**.

5. **Nhận webhook từ provider**:
   - Endpoint chỉ nhận `POST`, ví dụ `/webhooks/sepay`.
   - Xác minh nguồn gọi bằng secret/signature hoặc Basic Auth theo yêu cầu provider; SePay nêu xác thực Basic Auth `merchant_id:secret_key` và yêu cầu phản hồi HTTP 200 với `success=true` trong 30 giây. [developer.sepay](https://developer.sepay.vn/vi)
   - Kiểm tra `amount`, `order_code/content`, trạng thái giao dịch, chống replay bằng ID giao dịch.
   - Cập nhật `payment_intents` theo cơ chế **idempotent**: nếu webhook lặp lại, không kích hoạt gói hai lần.

6. **Kích hoạt quyền lợi**:
   - Khi `paid`: tạo/gia hạn `subscriptions`, cộng credits nếu mô hình là prepaid, ghi `ledger_entries`.
   - Gửi email xác nhận và cho phép tải hóa đơn nếu có.
   - Nếu số tiền không khớp: đặt `underpaid/overpaid`, không tự động kích hoạt; tạo hàng đợi xử lý hoặc hoàn tiền theo chính sách.

7. **Đối soát và xử lý ngoại lệ**:
   - Cron mỗi 5–15 phút gọi API tra cứu giao dịch cho các đơn `pending` sắp hết hạn.
   - Lưu toàn bộ webhook raw để tái xử lý.
   - Có trang admin: tìm theo `order_code`, số tiền, thời gian, trạng thái; chức năng “đối soát thủ công” chỉ dành cho admin có quyền cao.

## API backend tối thiểu

```http
POST /api/billing/checkout
{ "plan_id": "pro_monthly" }

GET /api/billing/payments/{payment_id}
→ { status, amount, qr_url, expires_at, order_code }

POST /webhooks/sepay
→ xác minh và cập nhật payment

POST /api/billing/payments/{payment_id}/cancel
→ chỉ cho phép khi chưa paid
```

Với SePay, luồng mẫu gồm ba phần: tạo đơn và QR, endpoint kiểm tra trạng thái cho frontend, và endpoint webhook nhận giao dịch. [developer.sepay](https://developer.sepay.vn/vi/sepay-webhooks/tao-qr-va-form-thanh-toan)

## Ví dụ QR chuyển khoản

SePay sử dụng định dạng ảnh QR dạng:

```text
https://vietqr.app/img?acc=SO_TAI_KHOAN&bank=TEN_NGAN_HANG&amount=SO_TIEN&des=NOI_DUNG
```

Ví dụ:

```text
https://vietqr.app/img?acc=0123456789&bank=Vietcombank&amount=199000&des=SAAS-8F3K2M
```

QR này giúp app ngân hàng điền sẵn người nhận, số tiền và nội dung; nhưng hệ thống vẫn phải xác nhận bằng webhook, không nên mở khóa dịch vụ chỉ vì khách tự bấm “đã chuyển khoản”. [developer.sepay](https://developer.sepay.vn/vi/sepay-webhooks/tao-qr-va-form-thanh-toan)

## Bảo mật bắt buộc

- Không để frontend quyết định `paid`; chỉ backend xử lý webhook và API đối soát.
- Lưu `provider_transaction_id` duy nhất, tạo unique index để chống xử lý trùng.
- Kiểm tra số tiền bằng số nguyên VND, tránh lỗi số thập phân.
- Giới hạn rate-limit, ghi IP, timestamp và raw payload của webhook.
- Không đưa `secret_key`, token, thông tin tài khoản ngân hàng vào frontend.
- Hết hạn QR và payment intent; QR cũ không nên tái sử dụng cho đơn khác.
- Với VietQR API, tài liệu nêu mã QR có thời hạn khả dụng 15 phút trong một luồng cụ thể; hết hạn thì cần tạo mã mới. [doc.vietqr](https://doc.vietqr.vn/doc/api-vietqr-callback/api-vietqr-host2client)

## Lộ trình MVP

- **Tuần 1**: mô hình billing, tạo payment intent, QR động, trang checkout, polling.
- **Tuần 2**: webhook, idempotency, kích hoạt subscription, email, audit log.
- **Tuần 3**: sandbox test, đối soát, xử lý underpaid/overpaid, trang admin.
- **Sau đó**: thêm invoice/VAT, refund, đa tiền tệ, thẻ quốc tế nếu cần.

Nếu mục tiêu là **miễn phí cho merchant**, bắt đầu bằng **SePay webhook + QR VietQR động** là thực tế nhất; nếu cần hóa đơn điện tử, đối soát doanh nghiệp, hoàn tiền và quy mô lớn, hãy dự trù chi phí cho VietQR API hoặc cổng thanh toán có hợp đồng. [doc.vietqr](https://doc.vietqr.vn/doc/phan-mem-vietqr-biz/gioi-thieu-chung/chinh-sach/bang-gia-va-phi)
