# Supabase and persistence boundary

## Current architecture

OwpenGram is a Go MTProto server. Its application state is persisted through
its own PostgreSQL store and versioned SQL migrations in
`deploy/migrations`. The server also supports its own embedded PostgreSQL
runtime, external PostgreSQL through `TELESRV_POSTGRES_DSN`, and S3-compatible
media storage.

The Supabase project currently connected for this deployment is `Gerna`.
At the time of this audit its `public` schema contains no application tables.
Its migration history includes an earlier application schema followed by
migrations that removed those tables.

## Decision: do not point the server at Supabase blindly

The MTProto server's PostgreSQL schema is not a generic chat schema. It
contains protocol state, authorizations, sessions, update sequencing,
messages, channels, media metadata, moderation, and many related invariants.
The canonical schema and migration history live in this repository.

Do not create a second set of users/chats/messages in Supabase or apply the
entire migration directory to the connected project as an exploratory step.
That would create a second source of truth and could make account identity,
message delivery, or update state inconsistent.

For the first deployment, keep the server's canonical PostgreSQL store as the
source of truth. Use the existing embedded PostgreSQL option for a self-hosted
single-node installation, or provision a dedicated external PostgreSQL database
and configure `TELESRV_POSTGRES_DSN`. Keep media on local disk or an S3
compatible backend as configured by `TELESRV_BLOB_BACKEND`.

## Appropriate Supabase role

Supabase can be added later for a separately scoped companion service, such as
an operator dashboard, a public website, analytics, or auxiliary configuration.
That integration must use an explicit service boundary and least-privilege
credentials. It must not bypass the server's domain services or write directly
to the MTProto tables.

Before enabling such a service, define:
- which data it owns (and which data remains owned by the MTProto server);
- the identity mapping between Supabase Auth users and server accounts;
- whether data is copied asynchronously or queried through a server API;
- RLS policies and service-role boundaries;
- retention, backup, and recovery procedures.

## Production secrets and safety

Never commit `.env`, database passwords, Supabase service-role keys, S3
secrets, SMTP credentials, or the admin UI password/token. Use the deployment
platform's secret manager. Do not expose PostgreSQL, MinIO, or the admin API
directly to the public internet; put public HTTP interfaces behind HTTPS and
restrict administrative access.
