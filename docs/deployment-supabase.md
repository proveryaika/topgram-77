# TopGram with Supabase PostgreSQL

This repository is the **TopGram MTProto application server**. Supabase is used as its managed PostgreSQL database; it does not host the long-running MTProto TCP/WebSocket server.

Project currently selected for this deployment:
- Supabase project: `Gerna`
- Project ref: `gqglzfwveswpskbkyhte`
- Region: `eu-west-1`

## What runs where

- **TopGram server (VPS/container):** MTProto TCP, WebSocket transport, auth-code delivery, chat/group/channel logic, message updates, built-in admin API, and optional web client.
- **Supabase PostgreSQL:** durable TopGram application state. The server applies its embedded SQL migration chain automatically at startup through `postgres.MigrateAndStatus`.
- **Media:** use the server's local filesystem backend initially, or a separately configured AWS S3/MinIO-compatible store. The current TopGram S3 adapter expects a bare `host[:port]` endpoint; Supabase Storage's S3 endpoint includes the `/storage/v1/s3` path prefix, so it is **not directly compatible** with this adapter yet.
- **Realtime:** TopGram already delivers chat updates through its own MTProto update/outbox pipeline and PostgreSQL notifications. Supabase Realtime is not a replacement for the server.
- **Auth:** TopGram has its own account/auth-key model in the application's `public` schema. Supabase Auth's `auth.users` is not the TopGram user directory and should not be used to mirror accounts.

## PostgreSQL connection

The server uses PostgreSQL session-level advisory locks during migrations and PostgreSQL `LISTEN/NOTIFY` for read-model invalidation. Use either:

1. Supabase **Session Pooler** (recommended when the VPS is IPv4-only; normally port `5432`), or
2. a direct PostgreSQL connection if the VPS has working IPv6 / the project's direct connection is reachable.

Do **not** use Supabase Transaction Pooler (port `6543`): transaction pooling does not preserve session-level advisory locks or `LISTEN/NOTIFY` sessions.

In Supabase Dashboard → **Connect**, copy the Session Pooler connection string and set it as a secret on the TopGram host:

```env
TELESRV_POSTGRES_MODE=external
TELESRV_POSTGRES_DSN=postgresql://postgres.<PROJECT_REF>:<DB_PASSWORD>@<SESSION_POOLER_HOST>:5432/postgres?sslmode=require
TELESRV_POSTGRES_MAX_CONNS=10
TELESRV_POSTGRES_MIN_CONNS=2
```

Replace the placeholders with the values shown by the dashboard. Do not commit the real DSN or database password to Git. Keep SSL enabled.

On first server startup, the embedded migration runner creates the TopGram schema and advances it to the latest version. Do not hand-create chat, user, channel, or message tables and do not manually mark migrations as applied. The migration runner also performs a one-time phone-identity canonicalization step before later migrations.

## Email-based registration

The email-as-identity registration flow is already implemented in the server. Its randomly generated display phone number is **cosmetic**; it is not a leased SIM, cannot receive SMS, and does not provide a telephone identity.

To enable actual email registration, configure a real SMTP provider (or a secured OTP webhook) on the TopGram host. Example SMTP setup:

```env
TELESRV_EMAIL_SIGNUP_ENABLE=true
TELESRV_EMAIL_CODE_DELIVERY_PROVIDER=smtp
TELESRV_SMTP_HOST=<SMTP_HOST>
TELESRV_SMTP_PORT=587
TELESRV_SMTP_USERNAME=<SMTP_USERNAME>
TELESRV_SMTP_PASSWORD=<SMTP_PASSWORD>
TELESRV_SMTP_FROM=<VERIFIED_SENDER_EMAIL>
TELESRV_SMTP_FROM_NAME=TopGram
TELESRV_SMTP_TLS=starttls
```

The server validates these settings at startup. Do not enable email signup until a working sender and credentials are configured. The fixed development code provider is for local testing only; it is not suitable for public registration.

A real virtual phone number requires a number/SMS provider account and a provisioned number. The current random display number must not be presented as one.

## Network and client requirements

- Set `TELESRV_LISTEN=0.0.0.0:2398` and `TELESRV_ADVERTISE_IP` to the server's real public IP.
- Keep `TELESRV_WEBSOCKET_ENABLE=true` for browser clients.
- `TELESRV_WEB_CLIENT_ENABLE=true` serves the web client only if that client has been embedded in the built server binary.
- Open the MTProto TCP port (default `2398`) in the VPS firewall. Put the web-facing HTTP/WebSocket endpoint behind TLS/reverse proxy if using a public domain.
- Configure a strong admin UI password, API token, and session key. Do not expose pprof (`127.0.0.1:6060`) to the public Internet.
- The server repository does not contain the native Android/iOS/Desktop client source. Multi-account UI changes must be made in the corresponding client repository/build; the server can store multiple authorizations but cannot add a client-side “Add account” button.

## First-start verification

After deploying the server with the secrets above:

1. Confirm startup logs show `PostgreSQL schema migrated` with `schema_dirty=false`.
2. Confirm the server process remains healthy and the admin panel can read the server identity.
3. Register a test account and verify the code arrives at the mailbox.
4. Sign in from two separate client sessions and verify both authorizations appear in account settings.
5. Create a private chat, a group, and a public/private channel; send messages and verify history and offline updates after reconnect.
6. Upload and download a test photo/document; verify the blob backend and local staging disk have sufficient space.
7. Run Supabase project security/performance/health checks after the migration.

The database can be prepared by the application migration runner, but this repository change alone does not deploy the long-running server. A VPS/container host, its network address, and server-side secrets are required for that step.
