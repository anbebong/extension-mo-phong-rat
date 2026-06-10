# Cookie Sync

Extension Chrome (Manifest V3) tự động gửi cookie và dữ liệu localStorage/sessionStorage
của một domain được cấu hình lên một server Golang chạy local.

## Thành phần

### 1. `server/` — Server Golang

- File: `main.go`
- Lắng nghe tại `127.0.0.1:8787`
- Lưu dữ liệu ra file JSON (không dùng database)

**Endpoints:**

| Method | Path                  | Mô tả                                              |
|--------|-----------------------|-----------------------------------------------------|
| POST   | `/cookies`             | Nhận `{ domain, cookies: [...] }`, ghi vào `cookies.json` |
| GET    | `/cookies?domain=...`  | Trả về mảng cookie đã lưu cho domain đó            |
| POST   | `/storage`             | Nhận `{ domain, url, localStorage, sessionStorage }`, ghi vào `storage.json` |
| GET    | `/storage?domain=...`  | Trả về dữ liệu storage đã lưu cho domain đó        |

Chạy server:
```
cd server
go run .
```

### 2. `extension/` — Chrome Extension (MV3)

- `manifest.json` — khai báo permissions (`cookies`, `storage`, `alarms`),
  `host_permissions` (`<all_urls>` + server local), content script.
- `config.js` — đọc/ghi cấu hình `serverUrl` và `domain` trong `chrome.storage.local`.
- `background.js` — service worker:
  - Lắng nghe `chrome.cookies.onChanged`. Khi cookie của domain cấu hình đổi
    → debounce 1s → `pushCookies()` lấy toàn bộ cookie của domain (kể cả `httpOnly`)
    và POST lên `/cookies`.
  - Khi extension khởi động/cài đặt → tự động `pushCookies()`.
  - Nhận message `pushStorage` từ content script → POST lên `/storage`.
- `content.js` — chạy trên mọi trang (`document_idle`):
  - Kiểm tra hostname của trang có khớp domain cấu hình không.
  - Nếu khớp, đọc toàn bộ `localStorage` và `sessionStorage`, gửi về background
    qua `chrome.runtime.sendMessage({ type: "pushStorage", ... })`.
- `popup.html` / `popup.js` — giao diện cấu hình:
  - Nhập **Server URL** (mặc định `http://127.0.0.1:8787`).
  - Nhập **Domain** cần theo dõi (vd `example.com`).
  - Nút **Lưu** — ghi cấu hình vào `chrome.storage.local`.
  - Nút **Push ngay** — kích hoạt `pushCookies()` thủ công.

## Cách hoạt động tổng quát

1. Người dùng cấu hình domain cần theo dõi qua popup.
2. Khi cookie của domain đó thay đổi (đăng nhập, refresh token, v.v.),
   extension tự động gửi toàn bộ cookie hiện tại lên server Golang.
3. Khi mở/reload trang thuộc domain đó, content script đọc localStorage/sessionStorage
   và gửi lên server.
4. Server ghi đè dữ liệu mới nhất vào `cookies.json` / `storage.json` theo key là domain.

> Lưu ý: extension chỉ **gửi** dữ liệu lên server, **không** có chức năng tự động
> đọc lại và áp dụng (set) cookie/storage ở máy khác. Nếu cần khôi phục đăng nhập
> ở máy khác, phải tự lấy dữ liệu từ `cookies.json`/`storage.json` và áp dụng thủ công
> hoặc bổ sung thêm tính năng pull + apply.

## Cài đặt extension

1. Mở `chrome://extensions`
2. Bật "Developer mode"
3. "Load unpacked" → chọn thư mục `extension/`
4. Mở popup, cấu hình Server URL và Domain, bấm Lưu

## Test nhanh

1. Chạy `go run .` trong `server/`
2. Cấu hình extension như trên với domain mong muốn
3. Đăng nhập vào trang đó hoặc bấm "Push ngay"
4. Kiểm tra `server/cookies.json` và `server/storage.json` để xác nhận dữ liệu đã được lưu

## Bảo mật / lưu ý

- `cookies.json` và `storage.json` có thể chứa session token, access token nhạy cảm
  → đã thêm vào `.gitignore`, không nên commit hoặc chia sẻ.
- Việc gửi từ extension tới `http://127.0.0.1:8787` không bị chặn mixed-content
  dù trang đang mở là HTTPS, vì request xuất phát từ background service worker
  của extension (không phải từ context trang web) và đã được khai trong `host_permissions`.
- Cookie `httpOnly` vẫn đọc được qua `chrome.cookies` API (extension có quyền cao hơn JS trang web).
- Token lưu trong `localStorage`/`sessionStorage` được lấy qua content script,
  chỉ hoạt động khi trang đó được mở và khớp domain cấu hình.
