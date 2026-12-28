# API logging

The API writes the same structured records to stdout and to a daily file. Text is the default.

| Variable | Default | Description |
|---|---|---|
| `LOG_FORMAT` | `text` | Use `text` for key-value lines or `json` for one JSON object per line. |
| `LOG_DIR` | `logs` | Directory relative to the API process's working directory unless an absolute path is provided. |

Files are named `economist-api-YYYY-MM-DD.log` using the UTC date. The API appends to the current day's file across restarts and opens the next file on the first write of the new day. Existing files are retained. If file output fails after startup, terminal logging continues and the API reports the failure to stderr.

Search for `request_id` to follow one request through the API. The API also returns that ID in the `X-Request-ID` header. Search for `session_id` to follow authenticated requests across a login session. Access tokens issued before session correlation was added continue to work and gain a session ID at the next login. Browser logs are available in the developer console and use the same request IDs for HTTP activity.
