# API logging

The API writes the same structured records to stdout and to a daily file. Text is the default.

| Variable | Default | Description |
|---|---|---|
| `LOG_FORMAT` | `text` | Use `text` for key-value lines or `json` for one JSON object per line. |
| `LOG_DIR` | `logs` | Directory relative to the API process's working directory unless an absolute path is provided. |

Files are named `economist-api-YYYY-MM-DD.log` using the UTC date. The API appends to the current day's file across restarts and opens the next file on the first write of the new day. Existing files are retained. If file output fails after startup, terminal logging continues and the API reports the failure to stderr.

Search for `request_id` to follow one request through the API. The API also returns that ID in the `X-Request-ID` header. Search for `session_id` to follow authenticated requests across a login session. Browser logs are available in the developer console and use the same request IDs for HTTP activity.

## Persistent sign-in

Apply the Goose migrations in `migrations/` before deploying the API. The browser and API must be served from the same public origin. Set `APP_ORIGIN` to the browser-facing origin, such as `https://economist.example`, without a trailing slash. Local development defaults to `http://localhost:5173` through Vite. If Vite uses another port, set `APP_ORIGIN` to match it. The API no longer requires `JWT_SECRET`. Existing users will need to sign in once after upgrading.

Sessions expire after seven days without activity or thirty days after sign-in. PostgreSQL checks both deadlines and the account status during protected requests. Sign-out removes the session immediately. Expired rows can be pruned during database maintenance.

```sql
delete from auth_sessions
where expires_at <= now() or last_seen_at <= now() - interval '7 days';
```

The `auth.repository` component records the `lookup_session` operation and its duration. Credentials and credential hashes are excluded from logs.
