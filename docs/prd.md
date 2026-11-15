# PRD — Multi-Broker Market Data API trên MetaTrader 5

**Phiên bản:** 1.3  
**Trạng thái:** Draft — cần chốt các quyết định tại Mục 17  
**Sản phẩm:** API giá thị trường từ nhiều broker, kèm dashboard, đăng nhập Google và thanh toán online  
**Nguồn dữ liệu dự kiến:** MetaTrader 5, thông qua account do công ty vận hành

> **Lưu ý về QR:** VietQR/NAPAS 247 phù hợp cho chuyển khoản qua các ngân hàng và ứng dụng tham gia. MoMo và ZaloPay cần được tích hợp qua kênh merchant chính thức của từng ví hoặc một payment provider hỗ trợ các kênh đó. V1 không cam kết có một mã QR duy nhất được mọi ứng dụng ngân hàng, MoMo và ZaloPay quét và thanh toán như nhau.

---

## 1. Tóm tắt sản phẩm

Sản phẩm cung cấp API dùng chung để khách hàng lấy giá từ các feed broker kết nối qua MetaTrader 5. Công ty vận hành terminal/account, chuẩn hóa quote, quản lý account dự phòng và phân phối dữ liệu qua REST API và WebSocket.

Khách hàng sử dụng dashboard để đăng ký, đăng nhập nhanh bằng Google, quản lý project/API key, chọn gói dịch vụ và thanh toán. Khách hàng truy cập Market Data API bằng **API key**, không dùng Google token để gọi API dữ liệu.

### Phạm vi ban đầu

- Khoảng 4–5 broker/feed group, dự kiến gồm GTC, Markets4you/Market4you, Exness, Vantage và RoboForex. Tên pháp nhân, MT5 server và quyền phân phối phải xác minh riêng.
- Mỗi feed có một tài khoản chính và ít nhất một tài khoản dự phòng.
- Symbol ưu tiên: **XAUUSD** và **BTCUSD**, tùy khả năng cung cấp thực tế của từng feed.
- Quote mới nhất qua REST và stream best-effort qua WebSocket.
- Không lưu lịch sử market data. Chỉ cache quote tạm thời trong bộ nhớ.
- Không cam kết SLA, tick completeness hoặc latency đầu-cuối.
- Đăng nhập/đăng ký dashboard bằng Google.
- Thanh toán tại Việt Nam qua VietQR/chuyển khoản ngân hàng, MoMo và ZaloPay, tùy trạng thái tích hợp và merchant approval.
- Khách hàng tự kết nối MT5 của họ là giai đoạn sau.

---

## 2. Quyết định và giả định sản phẩm

| Chủ đề | Quyết định/giả định |
|---|---|
| Feed dùng chung | Công ty vận hành nguồn MT5 và phân phối feed cho nhiều khách hàng. |
| “Hợp nhất” | Chuẩn hóa schema và failover trong cùng một feed; **không** trộn giá giữa broker trong V1. |
| Account pool | Một route chính và một hoặc nhiều route dự phòng; V1 mặc định active-primary, standby-secondary. |
| Mã giao dịch | XAUUSD và BTCUSD là ưu tiên, không phải cam kết broker nào cũng hỗ trợ. |
| Dữ liệu | Snapshot quote và WebSocket best-effort; polling có thể bỏ lỡ tick trung gian. |
| SLA | Không có SLA khách hàng cho market data trong V1. |
| Lưu trữ market data | Không lưu bền vững; cache RAM ngắn hạn. |
| Lưu dữ liệu vận hành | Có lưu user, tenant, cấu hình, API key hash, subscription và giao dịch thanh toán để vận hành dịch vụ. |
| Đăng nhập | Google Sign-In/OIDC cho dashboard. Market Data API tiếp tục dùng API key. |
| Thanh toán Việt Nam | VietQR/chuyển khoản ngân hàng, MoMo và ZaloPay qua các kênh được provider hỗ trợ. |
| Thanh toán định kỳ | QR/chuyển khoản không tự động trừ tiền theo kỳ; mặc định khách hàng thanh toán lại cho mỗi kỳ. |
| Khách hàng quốc tế | QR Việt Nam chỉ áp dụng cho phương thức/khu vực được hỗ trợ; phương thức quốc tế cần được xác định riêng. |
| Connector | Có thể đánh giá `mt5api`, nhưng không khóa sản phẩm vào một thư viện cụ thể. |

---

## 3. Mục tiêu và ngoài phạm vi

### 3.1 Mục tiêu

1. Cho khách hàng tạo tài khoản và vào dashboard nhanh bằng Google.
2. Cung cấp REST API và WebSocket cho quote từ feed đã chọn.
3. Hiển thị rõ provider, feed, symbol gốc, timestamp, độ mới và trạng thái dữ liệu.
4. Failover giữa account chính và dự phòng trong cùng feed, có thông báo cho khách hàng.
5. Cho phép khách hàng chọn gói và thanh toán qua QR phù hợp với kênh được hỗ trợ.
6. Chỉ kích hoạt hoặc gia hạn entitlement sau khi xác nhận thanh toán từ phía server/provider.
7. Không lưu market data lâu dài.

### 3.2 Ngoài phạm vi V1

- Đặt, sửa hoặc hủy lệnh giao dịch.
- Giá trung bình, best bid/offer hoặc feed tổng hợp liên broker.
- Bảo đảm nhận đủ mọi tick, thứ tự tick hoặc phát lại dữ liệu bị mất.
- Lưu tick history, candles hoặc lịch sử quote.
- Cam kết SLA, latency đầu-cuối hoặc thời gian failover.
- Khách hàng tự kết nối terminal MT5.
- Một QR duy nhất chắc chắn thanh toán được từ mọi ngân hàng, MoMo và ZaloPay.
- Tự động gia hạn bằng QR/chuyển khoản. Recurring payment của ví chỉ xem xét nếu provider hỗ trợ và được phê duyệt.
- Tích hợp thanh toán quốc tế bằng thẻ hoặc phương thức khác, trừ khi được bổ sung vào phạm vi riêng.

---

## 4. Người dùng và luồng sử dụng chính

### 4.1 Người dùng mục tiêu

- Nhà phát triển fintech/SaaS cần giá cho dashboard, ứng dụng hoặc cảnh báo.
- Doanh nghiệp muốn tích hợp nhiều feed broker bằng một schema API.
- Người phụ trách thanh toán hoặc quản trị workspace.
- Nhóm phát triển cần quản lý API key, project và hạn mức.

### 4.2 Luồng đăng ký

1. Người dùng chọn **“Tiếp tục với Google”**.
2. Google xác thực người dùng và trả thông tin danh tính tối thiểu.
3. Người dùng đồng ý Điều khoản sử dụng và Chính sách bảo mật của SaaS.
4. Hệ thống tạo user, workspace mặc định và project đầu tiên.
5. User trở thành Owner của workspace.
6. Dashboard hiển thị các feed, gói và điều kiện quyền truy cập hiện có.
7. API key được tạo theo thao tác riêng; không dùng Google access token để gọi Market Data API.
8. Quyền truy cập live feed được cấp theo gói/trial/entitlement đã cấu hình.

### 4.3 Luồng thanh toán QR

1. Owner hoặc Billing Admin chọn gói và kỳ thanh toán.
2. Hệ thống tạo invoice/payment order với số tiền, tiền tệ, mã tham chiếu và thời hạn.
3. Người dùng chọn kênh: ngân hàng/VietQR, MoMo hoặc ZaloPay.
4. Hệ thống hiển thị QR hoặc deeplink tương ứng với kênh đã chọn.
5. Payment provider/ngân hàng gửi webhook hoặc kết quả truy vấn giao dịch.
6. Backend xác minh thanh toán, cập nhật payment order và subscription theo cách idempotent.
7. Chỉ sau khi backend xác nhận thanh toán, hệ thống mới cấp hoặc gia hạn entitlement.
8. Dashboard hiển thị trạng thái và gửi biên nhận/thông báo phù hợp.

Trang return sau thanh toán chỉ giúp hiển thị trạng thái cho người dùng; **không** được coi là bằng chứng thanh toán.

---

## 5. Phạm vi và ưu tiên

| Ưu tiên | Tính năng |
|---|---|
| **P0 — MVP** | Google login/signup; workspace và role cơ bản; quản lý feed; MT5 connector; XAUUSD/BTCUSD theo khả năng từng broker; REST quote; WebSocket best-effort; cache RAM; account failover trong cùng feed; API key; gói/entitlement; VietQR/chuyển khoản; MoMo và ZaloPay qua tích hợp merchant được duyệt; webhook và đối soát thanh toán; dashboard quản trị. |
| **P1** | Khách hàng tự kết nối MT5; proxy candles/history on-demand nếu nguồn và quyền cho phép; cảnh báo feed; thanh toán quốc tế; recurring wallet payment nếu được hỗ trợ; MFA hoặc enterprise SSO. |
| **P2** | Feed composite liên broker với phương pháp riêng; thêm nguồn dữ liệu ngoài MT5; triển khai riêng cho doanh nghiệp. |

Từng phương thức thanh toán chỉ được quảng bá là “đã hỗ trợ” sau khi tích hợp production, kiểm thử webhook và hoàn tất merchant onboarding. Không hiển thị phương thức chưa sẵn sàng.

---

## 6. Yêu cầu xác thực và quản lý tài khoản

### AUTH-01 — Đăng nhập Google

- Dùng Google OAuth 2.0 / OpenID Connect, ưu tiên Authorization Code Flow với PKCE.
- Chỉ yêu cầu scope tối thiểu: `openid`, `email`, `profile`.
- Xác minh chữ ký và các claim cần thiết: `iss`, `aud`, `exp`, `nonce`; yêu cầu `email_verified = true` khi tạo tài khoản.
- Dùng Google `sub` làm định danh provider ổn định; không dùng email làm định danh duy nhất.
- Không lưu Google password hoặc giữ Google token lâu dài nếu không cần.
- Google login chỉ dành cho dashboard và control plane; không dùng Google token làm API key cho Market Data API.
- Hỗ trợ giao diện tiếng Việt và tiếng Anh cho luồng đăng nhập.

### AUTH-02 — Tạo tài khoản nhanh

Sau lần đăng nhập Google đầu tiên, hệ thống có thể tạo:

- Một user.
- Một workspace/tenant mặc định.
- Một membership với role `Owner`.
- Một project mặc định.
- Một profile billing cơ bản chưa có thông tin thanh toán nếu người dùng chưa mua gói.

Không tự cấp quyền truy cập live feed nếu chưa có trial hoặc entitlement hợp lệ.

### AUTH-03 — Tài khoản đã tồn tại và liên kết danh tính

- Nếu `Google sub` đã gắn với user, đăng nhập vào tài khoản đó.
- Nếu email Google trùng với tài khoản hiện có nhưng Google chưa được liên kết, không tự động gộp tài khoản chỉ dựa trên email.
- Yêu cầu người dùng đăng nhập vào tài khoản hiện có hoặc thực hiện quy trình xác minh rồi mới liên kết Google.
- Với lời mời workspace, email Google đã xác minh phải khớp với danh tính được mời hoặc người dùng phải xác nhận theo chính sách workspace.
- Không tạo nhiều tài khoản cho cùng một Google `sub`.

### AUTH-04 — Session và bảo vệ tài khoản

- Session dashboard dùng cookie `Secure`, `HttpOnly` và cấu hình `SameSite` phù hợp.
- Có chống CSRF cho thao tác thay đổi dữ liệu.
- Session phải hết hạn và có thể thu hồi khi logout hoặc khi tài khoản bị khóa.
- Giới hạn tốc độ login và callback; có cơ chế phát hiện lạm dụng.
- Yêu cầu xác thực lại trước một số thao tác nhạy cảm như thay đổi Owner hoặc xem lại thông tin quan trọng của API key.
- Cung cấp quy trình ngắt liên kết Google và xóa tài khoản, có kiểm tra ownership của workspace và trạng thái billing.

### AUTH-05 — Role và quyền

Các role đề xuất:

| Role | Quyền chính |
|---|---|
| `Owner` | Quản lý workspace, thành viên, gói, thanh toán và API key. |
| `Admin` | Quản lý project, thành viên và cấu hình theo quyền được cấp. |
| `Developer` | Quản lý project/API key và cấu hình tích hợp; không quản lý thanh toán. |
| `Billing Admin` | Xem gói, invoice và thanh toán; không mặc định được xem hoặc tạo API key. |
| `Read Only` | Xem dashboard và trạng thái được cấp quyền; không thay đổi cấu hình. |

MVP có thể triển khai tập role rút gọn, nhưng quyền billing và quyền API key phải tách được.

---

## 7. Yêu cầu thanh toán và QR

### PAY-01 — Các kênh thanh toán Việt Nam

| Kênh | Hình thức | Yêu cầu |
|---|---|---|
| **Ngân hàng/VietQR** | QR chuyển khoản, ưu tiên dynamic QR gắn với invoice/order. | Dùng chuẩn VietQR/NAPAS 247 hoặc chuẩn QR được ngân hàng/PSP chấp nhận. Cần cơ chế server-side để nhận thông báo hoặc đối soát giao dịch. |
| **MoMo** | Merchant QR và/hoặc deeplink theo API chính thức của MoMo. | Dùng merchant account và quy trình callback/đối soát được MoMo phê duyệt. |
| **ZaloPay** | Merchant QR và/hoặc deeplink theo API chính thức của ZaloPay. | Dùng merchant account và quy trình callback/đối soát được ZaloPay phê duyệt. |

- Một checkout có thể thống nhất về giao diện, order và billing logic.
- QR hoặc deeplink cụ thể phụ thuộc vào kênh được người dùng chọn.
- Không tự tạo hoặc giả lập QR merchant của ví.
- Khả năng một ứng dụng ví/ngân hàng quét được QR của kênh khác phải dựa trên xác nhận của provider, không được mặc định.
- Payment gateway/aggregator có thể được dùng nếu hỗ trợ đủ các kênh và webhook cần thiết. Không giả định một provider duy nhất hỗ trợ toàn bộ.

### PAY-02 — VietQR và đối soát chuyển khoản

- Ưu tiên **dynamic QR theo từng payment order**, gồm số tiền và mã tham chiếu duy nhất.
- Không dùng static QR làm phương thức duy nhất nếu cần cấp quyền tự động.
- QR payload chỉ là hướng dẫn chuyển tiền; bản thân QR không xác nhận giao dịch đã hoàn tất.
- Cần một trong các cơ chế đối soát server-side: webhook của PSP/ngân hàng, API truy vấn giao dịch, virtual account hoặc giải pháp được ngân hàng/PSP phê duyệt.
- Nếu chỉ có static QR và không có thông báo/đối soát tự động, khoản thanh toán cần quy trình kiểm tra thủ công; không được tự cấp quyền chỉ dựa trên ảnh chụp màn hình hoặc nút “Tôi đã thanh toán”.

### PAY-03 — Tạo payment order

Mỗi payment order tối thiểu có:

- `order_id` duy nhất.
- `tenant_id` và user khởi tạo.
- Gói, kỳ thanh toán và entitlement dự kiến.
- Số tiền, tiền tệ và trạng thái.
- Kênh thanh toán và payment provider.
- `payment_reference` duy nhất, không chứa thông tin cá nhân.
- Thời điểm tạo, hết hạn và cập nhật cuối.
- Provider transaction ID sau khi có giao dịch.
- Idempotency key.

Giá và tiền tệ phải được khóa trong order đã tạo; thay đổi giá không được âm thầm làm thay đổi order đang chờ thanh toán.

### PAY-04 — Luồng xác nhận thanh toán

1. Backend tạo order và gọi payment provider.
2. Backend lưu trạng thái `pending` cùng provider reference.
3. Frontend hiển thị chính xác số tiền, currency, QR/deeplink, nội dung chuyển khoản và thời hạn.
4. Payment provider gửi webhook hoặc backend truy vấn trạng thái giao dịch.
5. Backend xác minh chữ ký, provider transaction, số tiền, tiền tệ, order reference và trạng thái cuối.
6. Backend cập nhật payment order một cách idempotent.
7. Backend cấp entitlement chỉ sau khi giao dịch được xác nhận là đã thanh toán.
8. Dashboard cập nhật trạng thái và gửi thông báo.

Không được cấp quyền dựa trên query parameter, redirect URL, ảnh chụp màn hình hoặc xác nhận từ trình duyệt.

### PAY-05 — Trạng thái payment và subscription

**Payment order:**

- `created`
- `pending`
- `paid`
- `expired`
- `failed`
- `cancelled`
- `needs_reconciliation`
- `refund_pending`
- `refunded`

**Subscription/entitlement:**

- `trialing`
- `active`
- `past_due`
- `suspended`
- `cancelled`
- `expired`

Trạng thái payment và subscription phải được lưu riêng. Ví dụ, một payment order có thể đã `paid` trong khi subscription mới chờ xử lý entitlement.

### PAY-06 — Hết hạn, sai tiền và giao dịch bất thường

- QR có thời hạn cấu hình theo provider.
- Hết hạn QR không tự chứng minh giao dịch chưa xảy ra; server phải dựa trên trạng thái provider và đối soát.
- Payment thiếu tiền, thừa tiền, sai reference, trùng lặp hoặc không xác định được order phải chuyển sang `needs_reconciliation`.
- Không cấp entitlement tự động khi số tiền hoặc order không khớp.
- Giao dịch muộn cần được xác minh. Nếu không thể tự đối soát an toàn, chuyển xử lý thủ công.
- Khi nhận webhook lặp hoặc không theo thứ tự, hệ thống phải idempotent và không cấp entitlement hai lần.
- Có quy trình refund và xử lý entitlement khi refund thành công.

### PAY-07 — Subscription và gia hạn

- Mặc định QR/chuyển khoản là thanh toán theo từng invoice; không tự động trừ tiền định kỳ.
- Trước khi subscription hết hạn, dashboard và email có thể nhắc người dùng tạo thanh toán kỳ tiếp theo.
- Gia hạn chỉ được tính khi backend xác nhận tiền đã vào.
- Thời gian grace period, nếu có, phải cấu hình được. Giá trị mặc định chưa chốt.
- Khi subscription hết hạn, hành vi entitlement phải rõ: ngừng live feed hoặc hạ xuống gói miễn phí nếu có.
- Tự động recurring qua wallet là tính năng riêng, chỉ triển khai nếu provider hỗ trợ, có consent và đã được phê duyệt.

### PAY-08 — Checkout, localization và khách hàng quốc tế

- QR Việt Nam ưu tiên giao dịch bằng **VND**.
- Giá hiển thị phải khớp với số tiền gửi sang payment provider.
- UI phải hiển thị currency, số tiền, tên kênh và trạng thái rõ ràng.
- Khách hàng quốc tế không được mặc định có thể thanh toán bằng VietQR, MoMo hoặc ZaloPay.
- Nếu hỗ trợ khách hàng quốc tế trước khi có phương thức thanh toán phù hợp, cần quy trình bán hàng/thanh toán thủ công được công bố rõ; không để checkout dẫn tới phương thức không dùng được.
- Các phương thức quốc tế như thẻ hoặc chuyển khoản quốc tế là phạm vi riêng.

### PAY-09 — Invoice, biên nhận và thuế

- Lưu payment/invoice record đủ cho đối soát, hỗ trợ khách hàng và kế toán.
- Thông tin invoice/e-invoice cần tuân theo yêu cầu pháp lý và tư vấn thuế áp dụng.
- Bản ghi payment không được chứa market data.
- Chỉ chia sẻ dữ liệu người mua tối thiểu cần thiết với payment provider.
- Việc lưu trữ chứng từ tài chính theo thời hạn pháp luật không làm thay đổi nguyên tắc không lưu lịch sử quote.

---

## 8. Yêu cầu nguồn dữ liệu MT5

### DATA-01 — Provider, feed và account pool

| Khái niệm | Ý nghĩa |
|---|---|
| `provider_id` | Broker hoặc nhà cung cấp đã xác minh. |
| `feed_id` | Nguồn giá cụ thể, gắn với provider, MT5 server, account profile và quyền phân phối. |
| `account_pool` | Tài khoản/terminal primary và standby của feed. |
| `source_instance_id` | ID opaque của route đang hoạt động, không chứa thông tin đăng nhập. |
| `route_generation` | Số phiên bản tăng khi route của feed thay đổi. |

Một provider có thể có nhiều feed nếu khác MT5 server, loại account, price profile, sản phẩm hoặc quyền phân phối. Khách hàng gọi theo `feed_id`, không chỉ theo tên broker.

### DATA-02 — “Hợp nhất” và failover

- Hợp nhất nghĩa là chuẩn hóa API và quản lý route trong cùng feed.
- Không trộn Bid/Ask từ hai provider hoặc hai route.
- Không tự chuyển sang broker khác khi feed khách hàng chọn bị lỗi.
- Failover chỉ xảy ra trong cùng account pool/feed đã cấu hình.
- Nếu route đổi, phát `source_changed`, thay `route_generation` và cập nhật `source_instance_id`.
- Không failover mặc định chỉ vì giá đứng yên; thị trường có thể ít giao dịch hoặc đóng cửa.
- Account standby phải được kiểm tra symbol và metadata trước khi dùng.
- Failover có thể gây gián đoạn hoặc bước nhảy giá; không cam kết tính liên tục.

### DATA-03 — Connector MT5

- Connector chạy trên môi trường có terminal MT5 do công ty quản lý.
- Connector chủ động mở kết nối outbound TLS; không yêu cầu mở cổng inbound.
- Gửi heartbeat, trạng thái terminal và quote.
- Reconnect theo backoff khi mất kết nối.
- Không có thao tác đặt lệnh.
- Không gửi broker credentials cho khách hàng.
- Ưu tiên account read-only nếu broker hỗ trợ.
- Cô lập terminal/account phù hợp với yêu cầu của từng feed.
- Polling interval phải được kiểm thử theo provider; polling snapshot có thể bỏ lỡ tick trung gian.

`mt5api` là lựa chọn cần đánh giá, không phải phụ thuộc bắt buộc. Trước production cần kiểm tra license, tương thích MT5, reconnect, timestamp, khả năng lấy quote và dữ liệu lưu tại máy terminal.

### DATA-04 — Mapping và metadata

Với từng feed/instrument phải lưu:

- `instrument_id`
- `symbol` chuẩn dùng trong API
- `source_symbol` thực tế của MT5
- `asset_class`
- `instrument_type`: `CFD`, `spot`, `future` hoặc `unknown`
- `base_currency`, `quote_currency` nếu có
- `digits`, `tick_size`, `contract_size` nếu nguồn cung cấp và đã xác minh

Tên giống nhau không đồng nghĩa sản phẩm giống nhau. Nếu chưa xác minh loại hợp đồng, trả `unknown`.

### DATA-05 — Quote và timestamp

Quote có thể gồm Bid, Ask, Last, Mid và spread. Quy tắc:

- Giá trả dưới dạng chuỗi decimal.
- Không thay `Last` bằng Bid hoặc Ask.
- Không tính Mid khi thiếu hoặc giá không hợp lệ.
- Nếu `bid > ask`, gắn quality flag.
- Không tự điền volume bằng 0; V1 không cần volume.
- Không xem `Last` của CFD/OTC là giao dịch cuối cùng trên một sàn tập trung.

Tách rõ:

- `source_time_utc`: timestamp từ source nếu xác minh được.
- `observed_at`: thời điểm connector đọc được snapshot từ MT5.
- `received_at`: thời điểm hệ thống SaaS nhận snapshot.
- `observation_age_ms`: độ tuổi kể từ lần nhận snapshot gần nhất.
- `source_time_age_ms`: độ tuổi của timestamp source nếu có.

Một poll thành công có thể cập nhật `observed_at` dù giá không đổi. Điều này không có nghĩa broker vừa phát tick mới.

### DATA-06 — Trạng thái

**Trạng thái collector:**

- `connected`
- `degraded`
- `disconnected`
- `unknown`

**Trạng thái quote:**

- `available`
- `stale`
- `unavailable`

`connected` không bảo đảm broker vừa phát giá mới. Không tự suy luận thị trường đóng chỉ từ việc không có tick.

---

## 9. API contract đề xuất

Tất cả API dùng phiên bản `/v1`. Thời gian chuẩn là UTC khi timestamp source đủ tin cậy.

### 9.1 Market Data API

| Endpoint | Mục đích |
|---|---|
| `GET /v1/providers` | Danh sách provider được phép hiển thị. |
| `GET /v1/feeds` | Danh sách feed được cấp quyền cho tenant. |
| `GET /v1/instruments?feed_id=...` | Instrument khả dụng theo feed. |
| `GET /v1/quotes/latest?feed_id=...&symbols=...` | Quote mới nhất trong cache. |
| `GET /v1/feeds/{feed_id}/status` | Trạng thái collector, route và quote. |
| `POST /v1/stream-token` | Tạo token ngắn hạn để mở WebSocket. |
| `GET /v1/usage` | Usage và hạn mức tổng hợp. |

### 9.2 Billing API đề xuất

Các endpoint cụ thể có thể thay đổi theo kiến trúc, nhưng cần có chức năng tương đương:

| Endpoint | Mục đích |
|---|---|
| `GET /v1/billing/plans` | Danh sách gói và chu kỳ thanh toán. |
| `POST /v1/billing/checkout-sessions` | Tạo order/checkout cho một gói và kênh thanh toán. |
| `GET /v1/billing/checkout-sessions/{id}` | Kiểm tra trạng thái checkout/order. |
| `GET /v1/billing/subscription` | Xem subscription hiện tại. |
| `GET /v1/billing/invoices` | Xem invoice/biên nhận của workspace. |
| `POST /v1/webhooks/payments/{provider}` | Webhook từ payment provider; endpoint server-to-server. |

Dashboard auth dùng Google session. Billing API dùng session của user và kiểm tra role. Market Data API dùng API key.

### 9.3 Ví dụ response quote

```json
{
  "data": [
    {
      "provider_id": "exness",
      "feed_id": "feed_exness_mt5_a",
      "instrument_id": "ins_xauusd_001",
      "symbol": "XAUUSD",
      "source_symbol": "XAUUSDm",
      "asset_class": "commodity",
      "instrument_type": "unknown",
      "quote": {
        "bid": "3021.120",
        "ask": "3021.340",
        "last": null,
        "mid": "3021.230",
        "spread": "0.220"
      },
      "timestamps": {
        "source_time_utc": "2025-01-15T10:30:00.125Z",
        "observed_at": "2025-01-15T10:30:00.290Z",
        "received_at": "2025-01-15T10:30:00.310Z"
      },
      "age_ms": {
        "observation": 185,
        "source_time": 350
      },
      "status": {
        "collector": "connected",
        "quote": "available"
      },
      "capture_mode": "mt5_polling",
      "route": {
        "source_instance_id": "src_opaque_7f21",
        "generation": 4
      },
      "quality_flags": []
    }
  ],
  "errors": [],
  "meta": {
    "generated_at": "2025-01-15T10:30:00.320Z"
  }
}
```

Ví dụ trên chỉ minh họa schema, không biểu thị loại sản phẩm hoặc giá thực của một broker.

### 9.4 WebSocket

> **Sửa đổi 2026-11-15 (theo design spec `.paul/design/specs/pricehub.md`):** V1 triển khai REST + SSE (stream một chiều, best-effort như định nghĩa bên dưới); WebSocket hoãn lại và chỉ mở khi có khách hàng trả phí cần push. Nội dung §9.4 dưới đây giữ nguyên làm tham chiếu ban đầu; schema thông điệp WS chuyển thành phụ lục dự phòng trong `CONTRACT.md`.

```text
wss://api.example.com/v1/stream
```

- Dùng token ngắn hạn hoặc cơ chế xác thực an toàn; không đưa API key vào query string.
- Client đăng ký symbol theo `feed_id`.
- Message gồm `subscription_ack`, `quote`, `source_status`, `source_changed`, `heartbeat`, `error`.
- Không replay khi client reconnect.
- Client phải subscribe lại và đọc snapshot mới nhất.
- Queue bounded; client chậm có thể bị coalesce update hoặc disconnect.

---

## 10. Lưu trữ, bảo mật và quyền dữ liệu

### 10.1 Chính sách lưu trữ

| Loại dữ liệu | Chính sách |
|---|---|
| Quote đang hoạt động | Cache RAM, TTL ngắn; giá khởi điểm đề xuất 30 giây để kiểm thử. |
| Tick history/candles | Không lưu ở V1. |
| Market data trong database, backup hoặc warehouse | Không lưu. |
| WebSocket backlog | Không lưu bền vững; queue trong bộ nhớ có giới hạn. |
| User, workspace, role và config | Lưu trong control plane. |
| API key | Lưu hash hoặc qua secret management; secret chỉ hiển thị một lần. |
| Payment order, invoice, transaction reference | Lưu để vận hành, đối soát và tuân thủ; không chứa market data. |
| Logs và traces | Không ghi payload giá, Google token, API key đầy đủ hoặc broker credentials. |

Giá trị cache và stale threshold phải được cấu hình theo feed. Khi hết TTL hoặc hệ thống khởi động lại, không phục vụ quote cũ như dữ liệu mới.

### 10.2 MT5 và dữ liệu tạm trên đĩa

MT5 có thể tạo cache, history hoặc log tại data directory. Trước khi tuyên bố “không lưu dữ liệu ở bất kỳ nơi nào”, phải xác minh hành vi này.

- Cô lập data directory theo account/terminal.
- Không backup terminal data directory.
- Dùng volume mã hóa hoặc ephemeral nếu có thể.
- Kiểm soát pagefile, crash dump và log retention.
- Có quy trình xóa storage khi thay terminal hoặc kết thúc vận hành.

Nếu MT5 phải ghi dữ liệu tạm xuống đĩa, mô tả sản phẩm chính xác là **SaaS không lưu bền vững market data**, không phải “không bao giờ ghi market data xuống bất kỳ storage nào”.

### 10.3 Bảo mật thanh toán

- Dùng merchant API chính thức và secrets manager cho API key/webhook secret.
- Xác minh chữ ký webhook, timestamp và tính duy nhất của sự kiện.
- Dùng idempotency; webhook lặp không được tạo thanh toán hoặc entitlement trùng.
- Có thể dùng IP allowlist như lớp bổ sung, không thay cho xác minh chữ ký.
- Không tin thông tin thanh toán từ browser redirect.
- Không lưu mật khẩu ngân hàng, credential ví hoặc thông tin đăng nhập của khách hàng.
- Không ghi raw auth token hoặc secret vào logs.
- Nếu dùng payment gateway, phải xác nhận phạm vi dữ liệu và quyền sử dụng theo hợp đồng.

### 10.4 Quyền phân phối dữ liệu

Theo thông tin đầu vào, công ty có quyền phân phối API. Trước khi bật từng feed production, cần lưu hồ sơ xác nhận:

- Quyền phân phối real-time qua API.
- Khu vực được phép.
- Khách hàng cá nhân/tổ chức được phép.
- Quyền hiển thị cho người dùng cuối.
- Quyền khách hàng phân phối tiếp.
- Mục đích sử dụng và giới hạn người dùng.
- Quyền cung cấp history/backtest nếu tính năng đó được bổ sung.

Không mặc định quyền của một broker áp dụng cho broker khác hoặc mọi khu vực quốc tế.

---

## 11. Kiến trúc tham chiếu

```text
MT5 primary terminal ─┐
                     ├── MT5 collector/adapter
MT5 standby terminal ─┘             │
                                    │ outbound TLS
                                    ▼
                           Ingestion gateway
                                    │
                     Volatile queue/pub-sub
                                    │
                       Quote cache trong RAM
                           ┌────────┴────────┐
                           ▼                 ▼
                       REST API       WebSocket gateway
                           └────────┬────────┘
                                    ▼
                                Khách hàng

Dashboard / Google OIDC
         │
         ├── User, workspace, roles, API keys
         └── Billing service → Payment provider/bank/wallet
                                ├── VietQR/bank
                                ├── MoMo
                                └── ZaloPay
```

### Nguyên tắc kiến trúc

- Polling theo feed/instrument, không poll riêng cho từng khách hàng.
- Tách data plane khỏi control plane và billing plane.
- Không dùng durable queue cho market data.
- Cache/pub-sub market data không bật persistence.
- Billing records và control-plane metadata được lưu riêng với market data.
- Mỗi feed có định danh route riêng; không âm thầm đổi provider.
- Khi dịch vụ khởi động lại, quote cache trống và chờ dữ liệu mới.

---

## 12. Yêu cầu phi chức năng

### Market data

- Không có SLA khách hàng trong V1.
- Không bảo đảm uptime, latency đầu-cuối, tick completeness, thứ tự tuyệt đối hoặc replay.
- Có thể đặt mục tiêu kỹ thuật nội bộ để đo cache/API, nhưng không quảng cáo như SLA.
- Tách riêng tình trạng API và tình trạng feed broker.

### Auth và billing

- Dashboard hiển thị trạng thái thanh toán và entitlement rõ ràng.
- Mọi thao tác billing kiểm tra role ở server.
- Các thao tác payment cập nhật theo quy trình idempotent.
- Việc webhook chậm không được khiến frontend tự cấp quyền.
- Có quy trình support và đối soát cho payment `pending` hoặc `needs_reconciliation`.

### Quan sát và logging

Theo dõi tối thiểu:

- Connector heartbeat, poll success/failure và quote age.
- Số lần chuyển route.
- REST latency/error rate, WebSocket sessions và slow consumers.
- Google login failures và lỗi account linking, không log token.
- Payment conversion theo kênh, webhook failures, unmatched payments và thời gian đối soát.
- Rate limit và entitlement denial.

Không ghi giá quote, API key đầy đủ, Google token, broker credentials hoặc payment secrets vào log/trace.

---

## 13. Tiêu chí nghiệm thu

### 13.1 Google login và tài khoản

- Người dùng đăng nhập/đăng ký bằng Google thành công.
- Token và claim được xác minh; tài khoản không được tạo nếu email không đạt điều kiện xác minh đã quy định.
- Tài khoản mới có workspace mặc định và Owner.
- Không tạo trùng user theo cùng Google `sub`.
- Email trùng tài khoản hiện có không tự động làm gộp nếu chưa có xác minh phù hợp.
- Google token không dùng thay API key cho Market Data API.
- Logout, thu hồi session và kiểm soát role hoạt động.
- Người dùng phải đồng ý Điều khoản sử dụng và Chính sách bảo mật.

### 13.2 Thanh toán và QR

- Người dùng chọn được phương thức đang được bật cho tài khoản/khu vực.
- VietQR hiển thị đúng số tiền, mã tham chiếu và thời hạn.
- MoMo/ZaloPay chỉ được hiển thị khi tích hợp merchant tương ứng sẵn sàng.
- Payment order được cập nhật từ webhook hoặc truy vấn server-side.
- Browser redirect hoặc ảnh chụp màn hình không thể tự kích hoạt subscription.
- Webhook lặp không tạo entitlement hoặc giao dịch trùng.
- Sai tiền, sai reference hoặc giao dịch chưa đối soát không cấp quyền tự động.
- Thanh toán thành công cập nhật entitlement đúng gói/kỳ.
- QR hết hạn không tự bị coi là bằng chứng chắc chắn rằng chưa có thanh toán.
- Giao dịch refund cập nhật payment và entitlement theo chính sách đã cấu hình.
- Dashboard hiển thị trạng thái `pending`, `paid`, `expired` hoặc cần đối soát.

### 13.3 Market data

- Có thể truy vấn symbol theo `feed_id` ở từng broker đã bật.
- Quote gồm source, timestamp, age và trạng thái.
- API không tự chuyển sang broker khác khi feed được chọn lỗi.
- Failover trong cùng feed phát `source_changed`.
- Không ghép Bid/Ask từ các route.
- Symbol hoặc loại hợp đồng chưa xác minh được đánh dấu phù hợp, không suy diễn.
- WebSocket reconnect không phát lại tick đã mất.

### 13.4 Lưu trữ và bảo mật

- Market data không xuất hiện trong database, backup, durable queue, warehouse, logs hoặc traces.
- Payment, user và subscription records được lưu tách biệt khỏi market data.
- Không có Google token, API key đầy đủ hoặc broker credential trong log.
- Tenant không truy cập dữ liệu hoặc invoice của tenant khác.
- Revoked API key không thể tiếp tục gọi Market Data API.
- Terminal storage và crash dump được kiểm tra trước public launch.

---

## 14. Chỉ số thành công

### Đăng ký và onboarding

- Tỷ lệ hoàn tất đăng ký Google.
- Thời gian từ đăng nhập đến tạo project/API key.
- Tỷ lệ tài khoản tạo được workspace và bắt đầu dùng dịch vụ.
- Tỷ lệ lỗi account linking hoặc tạo trùng user.

### Thanh toán

- Tỷ lệ tạo checkout thành công theo kênh.
- Tỷ lệ thanh toán thành công theo VietQR, MoMo và ZaloPay.
- Thời gian trung bình từ tạo order đến xác nhận payment.
- Tỷ lệ payment `needs_reconciliation`.
- Tỷ lệ webhook lỗi, webhook trùng và refund.
- Tỷ lệ chuyển đổi từ tạo tài khoản sang gói trả phí.

### Dữ liệu

- Tỷ lệ poll thành công theo feed.
- Quote age theo feed.
- Số lần route chuyển và số lần không có standby hợp lệ.
- Số lỗi symbol mapping và timestamp.

Các chỉ số trên dùng cho cải tiến sản phẩm; không phải SLA.

---

## 15. Lộ trình triển khai

### Giai đoạn 0 — Kiểm chứng và chọn đối tác

- Chọn provider/feed đầu tiên.
- Kiểm tra connector MT5, `mt5api` hoặc adapter tương đương.
- Xác minh XAUUSD/BTCUSD và metadata.
- Kiểm tra account primary/standby và khả năng đăng nhập đồng thời.
- Xác nhận quyền phân phối theo khu vực và mục đích sử dụng.
- Chọn payment provider hoặc cách tích hợp riêng cho VietQR, MoMo và ZaloPay.
- Xác minh dynamic QR, webhook, truy vấn giao dịch, refund và settlement.
- Xác minh dữ liệu MT5 có bị ghi ra đĩa hay không.

### Giai đoạn 1 — MVP sandbox

- Google login/signup.
- Workspace, role và API key.
- Billing plans và checkout sandbox.
- Tích hợp sandbox cho các payment channel dự kiến.
- Một feed broker có primary/standby.
- REST quote, WebSocket và trạng thái feed.
- Cache RAM và test không lưu market data.
- Kiểm thử webhook, idempotency và payment reconciliation.

### Giai đoạn 2 — Public launch tại Việt Nam

- Bật từng payment channel sau khi merchant approval và production testing.
- Mở rộng lên 4–5 feed theo quyền dữ liệu và kết quả kiểm thử.
- Công bố rõ feed nào hỗ trợ từng symbol và payment method.
- Thiết lập quy trình support payment và feed outage.

### Giai đoạn 3 — Mở rộng

- Khách hàng tự kết nối MT5.
- Payment quốc tế nếu cần phục vụ khách hàng ngoài Việt Nam.
- History/candles on-demand nếu source và quyền cho phép.
- Feed composite liên broker theo một PRD riêng.

---

## 16. Rủi ro và biện pháp giảm thiểu

| Rủi ro | Tác động | Biện pháp |
|---|---|---|
| Khách hàng hiểu một QR dùng được cho mọi ngân hàng và ví | Thanh toán thất bại hoặc kỳ vọng sai | Tách phương thức theo VietQR, MoMo và ZaloPay; công bố phạm vi tương thích. |
| VietQR không có webhook/đối soát tự động | Không thể cấp quyền tự động an toàn | Chọn bank/PSP có API/webhook hoặc chấp nhận đối soát thủ công; không dựa vào ảnh chụp màn hình. |
| Webhook giả mạo hoặc phát lại | Cấp quyền sai hoặc giao dịch trùng | Verify signature, idempotency, đối chiếu trạng thái server-side. |
| QR hết hạn nhưng khách vẫn chuyển tiền | Tiền nhận nhưng order không được tự đối soát | Giữ order reference, kiểm tra trạng thái provider và quy trình `needs_reconciliation`. |
| QR/chuyển khoản không hỗ trợ recurring | Subscription hết hạn nếu khách quên gia hạn | Nhắc trước hạn, tạo invoice mới; không quảng cáo auto-renew. |
| Khách hàng quốc tế không dùng được phương thức VN | Không thể thanh toán | Giới hạn phương thức theo region; bổ sung thanh toán quốc tế ở giai đoạn riêng. |
| Google email trùng với tài khoản cũ | Tạo account trùng hoặc account takeover | Yêu cầu xác minh/liên kết an toàn, không auto-merge theo email. |
| Account standby có giá khác | Quote thay đổi khi failover | Metadata theo feed, báo route change, không trộn giá. |
| MT5 polling bỏ lỡ tick | Không phù hợp cho tick tape | Công bố best-effort và `capture_mode`; không hứa đầy đủ tick. |
| MT5 ghi dữ liệu tạm trên máy | Không phù hợp với cách hiểu “không lưu” | Kiểm tra data directory, không backup, dùng ephemeral storage nếu được; mô tả chính xác phạm vi lưu trữ. |
| Quyền phân phối không bao gồm downstream display | Khách hàng sử dụng vượt quyền | Entitlement theo khu vực, mục đích và quyền hiển thị/phân phối tiếp. |

---

## 17. Các quyết định cần chốt trước implementation

### P0 — Blocker

1. “Hợp nhất feed” có đúng là **chuẩn hóa API và failover trong cùng feed**, không tổng hợp giá liên broker?
2. Danh sách provider chính xác, pháp nhân, MT5 server và feed ID dự kiến là gì?
3. Account standby là warm hay cold? Broker có cho phép nhiều phiên cùng lúc không?
4. Thanh toán dùng một aggregator hay tích hợp từng kênh trực tiếp?
5. Payment provider nào hỗ trợ dynamic VietQR và đối soát tự động?
6. MoMo và ZaloPay có merchant account, API access và webhook production chưa?
7. Quyền phân phối có bao gồm hiển thị cho end-user và khách hàng quốc tế không?
8. “Không lưu dữ liệu” có cấm cả ghi market data tạm thời xuống đĩa tại máy chạy MT5 không?
9. Khách hàng quốc tế có được mua ở V1 không, và nếu có thì dùng phương thức thanh toán nào?

### P1 — Cần chốt trong pilot

10. Bảng giá, gói, chu kỳ thanh toán, có trial/free tier hay không.
11. Grace period sau ngày hết hạn subscription.
12. Chính sách refund, thanh toán thiếu/thừa và giao dịch muộn.
13. Hóa đơn/e-invoice và cách thu thập thông tin doanh nghiệp.
14. Ngôn ngữ dashboard mặc định và hỗ trợ locale/currency.
15. Ngưỡng cache, stale và polling interval theo từng feed.

---

## 18. Quy tắc ra mắt

Chỉ công bố một feed hoặc phương thức thanh toán là “được hỗ trợ” khi:

- Feed đã được kiểm tra về quyền phân phối, symbol mapping, account primary/standby và trạng thái dữ liệu; hoặc
- Payment method đã được merchant provider phê duyệt, kiểm thử end-to-end, xác minh webhook và xử lý các trường hợp lỗi/thanh toán trùng.

Không quảng bá API là feed composite, tick tape đầy đủ, dịch vụ có SLA hoặc một QR dùng chung cho mọi app ngân hàng và ví nếu các khả năng đó chưa được triển khai và xác minh.
