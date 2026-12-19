# Product Requirements & Design Specification (PRS)
## Mobile Terminal UI — Go + ttyd Web Terminal

| Metadata | Detail |
| :--- | :--- |
| **Nama Produk** | Go + ttyd Mobile Web Terminal |
| **Versi Dokumen** | 1.1 (Mobile UI Focus) |
| **Tanggal** | 19 Desember 2026 |
| **Fokus Utama** | Ergonomi Mobile (`100dvh`), Floating Action Button (FAB), & Single-File HTML |

---

## 1. Filosofi Desain Mobile Terminal UI
Menggunakan terminal di layar smartphone memiliki tantangan utama: **ruang layar terbatas** dan **keyboard virtual yang sering memotong area kerja**. Oleh karena itu, desain antarmuka ini menggunakan 3 prinsip utama:
1. **Viewport Maksimal (Full-Bleed Canvas):** Terminal (`<iframe>` ke `/terminal/`) mengisi $100\%$ lebar dan tinggi dinamis layar (`100dvh`), tanpa *header* atau *sidebar* permanen yang memakan tempat.
2. **Navigasi Ramah Jempol (Thumb-Zone FAB):** Seluruh navigasi dipindahkan ke pojok kanan bawah dalam bentuk tumpukan ikon melayang (*Floating Icon Stack*).
3. **Aman dari Elemen Sistem Mobile:** Menggunakan *safe-area inset* agar tombol tidak tertutup *notch* atau *gesture bar* (iOS/Android), serta `overscroll-behavior: none` agar layar tidak memantul (*bounce*) saat mengetik.

---

## 2. Tata Letak Layar & Wireframe (Mobile Portrait)

```text
+-----------------------------------+
|                                   |
|   Area Terminal Utama (ttyd)      |
|   100vw x 100dvh                  |
|   (iframe: /terminal/)            |
|                                   |
|                                   |
|                                   |
|  +-----------------------+  (>_ ) |  <- Icon 1: Terminal
|  | Bottom Sheet Drawer   |  ( ~ ) |  <- Icon 2: Status Proxy
|  | (Muncul saat ikon     |  ( ≡ ) |  <- Icon 3: Catatan Cepat
|  |  ditekan, tidak       |  ( ⚙ ) |  <- Icon 4: Setup / Config
|  |  menabrak kolom ikon) |  [ × ] |  <- Icon 5: Hide UI (Toggle)
|  +-----------------------+        |
|        safe-area-inset-bottom     |
+-----------------------------------+
```

### Spesifikasi Ukuran & Jarak (Spacing)
- **Ukuran Tombol FAB:** `44px × 44px` hingga `48px × 48px` (standar minimal *touch target* mobile).
- **Jarak Antar Ikon:** `10px` (`gap-2.5`).
- **Posisi FAB Stack:** `position: fixed; right: max(12px, env(safe-area-inset-right)); bottom: max(16px, env(safe-area-inset-bottom));`
- **Posisi Bottom Sheet Drawer:** Mengisi ruang kiri bawah dengan jarak aman `right: 76px` (agar tidak bertumpuk dengan kolom ikon kanan).

---

## 3. Spesifikasi Komponen & 4 Panel Utama

| Ikon / Panel | Fungsi Utama | Perilaku di Mobile |
| :--- | :--- | :--- |
| **1. Terminal (`>_`)** | Menampilkan sesi `ttyd` (`/terminal/`). | Aktif secara *default*. Mendukung *clipboard-read* & *clipboard-write*. |
| **2. Status (`~`)** | Informasi status proxy Go & endpoint aktif. | Menampilkan badge `127.0.0.1:7681`, path `/terminal/`, dan mode tampilan. |
| **3. Catatan Cepat (`≡`)** | Menyimpan *snippet* perintah bash/CLI. | `<textarea>` responsif yang tersimpan otomatis di `localStorage` (`go_ttyd_quick_notes`). |
| **4. Setup (`⚙`)** | Konfigurasi endpoint & tampilan UI. | Mengubah URL iframe terminal, label backend, tombol *reload* iframe, dan *reset default* (tersimpan di `localStorage`). |
| **5. Hide UI (`×`)** | Mode layar penuh murni. | Menyembunyikan seluruh ikon melayang dan menampilkan tombol kecil **`☰ Menu`** di pojok kanan bawah. |

---

## 4. Kebutuhan Teknis CSS & Responsivitas (Mobile-First)
Untuk memastikan stabilitas di Safari iOS dan Chrome Android, `index.html` wajib menerapkan:
- **Viewport Meta Tag:** `viewport-fit=cover` agar *safe-area-inset* berfungsi penuh.
- **Dynamic Viewport Height:** Menggunakan `h-[100dvh]` (bukan `h-screen` biasa) sehingga tinggi terminal otomatis menyesuaikan saat keyboard virtual muncul.
- **Anti-Bounce & Selection:** Menggunakan `overflow-hidden` dan `overscroll-behavior: none` pada `body`, serta `select-none` pada navigasi agar ikon tidak ikut terblok saat disentuh lama.

---

## 5. Rencana Peningkatan Mobile UX (Iterasi Berikutnya)
- **Virtual Quick Keys Bar:** Baris tombol pintas tipis di atas keyboard mobile (`Esc`, `Tab`, `Ctrl+C`, `↑`, `↓`, `←`, `→`) untuk mempermudah navigasi di CLI seperti `vim`, `htop`, atau `tmux`.
- **Draggable FAB:** Opsi menggeser posisi tumpukan ikon ke sisi kiri bagi pengguna kidal (*left-handed mode*).
- **Auto-Hide Drawer:** Menutup *bottom sheet drawer* otomatis ketika pengguna mulai mengetik atau menyentuh area terminal.