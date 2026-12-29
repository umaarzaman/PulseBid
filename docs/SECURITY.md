# Security

- **No Hardcoded Credentials**: `ADMIN_USERNAME`, `ADMIN_PASSWORD`, and `JWT_SECRET` are loaded from environment variables. Production startup fails if `JWT_SECRET` is under 32 characters or admin credentials are unset.
- **Constant-Time Auth Comparison**: Admin login uses `crypto/subtle.ConstantTimeCompare`.
- **SQL Injection Prevention**: All PostgreSQL queries use parameterized `$1, $2, ...` bindings via `pgx/v5`.
- **Rate Limiting**: IP-based rate limiting via Redis (distributed) or local token bucket fallback.
- **CORS**: Configurable via `CORS_ALLOWED_ORIGINS`.
