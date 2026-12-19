# felinoserver

Portal terminal mobile berbasis Go + ttyd dengan panel chat AI.

## Prasyarat

- Go 1.21+
- ttyd (opsional, untuk terminal web)
- tmux (opsional, untuk sesi terminal)
- Akses internet untuk chat AI (OpenRouter atau Vercel AI Gateway)

## Pemasangan

```bash
git clone https://github.com/ninofelino12/felinoserver.git
cd felinoserver
```

Buat file `.env` di folder project:

```env
PORT=8080
PORTAL_USER=admin
PORTAL_PASS=admin
OPENROUTER_API_KEY=sk-or-v1-...
# Atau Vercel AI Gateway:
# AI_GATEWAY_API_KEY=vck_...
# Neon / Postgres (untuk panel Codex):
# DATABASE_URL=postgres://user:pass@host/db?sslmode=require
```

## Menjalankan

```bash
./scripts/start.sh
```

Script ini mem-build binary `chromebook-portal` lalu menjalankannya.

Buka di browser:

```
http://localhost:8080
```

Login default: `admin` / `admin`.

## Menjalankan sebagai service (opsional)

```bash
./scripts/install-systemd.sh
systemctl --user start chromebook-portal.service
```

## Catatan

- `.env` tidak ikut commit (gitignored).
- Chat memakai OpenRouter jika key tersedia, lalu fallback ke Vercel AI Gateway.
- Data codex disimpan di Neon/Postgres. Lihat `docs/neon-codex.md` untuk skema dan endpoint.