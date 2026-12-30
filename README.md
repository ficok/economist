# Economist

Economist is a personal finance demo with React, Go, and PostgreSQL.

| Feature | Summary |
|---|---|
| Transactions | Record income and expenses in an account-specific ledger. Pick a date when creating a transaction. The table displays dates as `dd/mm/yyyy` and opens on the current month through today. View each currency balance and an estimated RSD total using the latest NBS middle rates via Frankfurter. |
| Expense categories | Assign any number of categories to an expense. Select a saved category or type a new name and choose **Add** in the transaction form. New categories are saved with the expense and are reusable within your account. Names match regardless of capitalization. |
| Income sources | Optionally assign one source to an income. Choose a saved source or a person in the directory, or type a standalone name and choose **Add**. Sources are saved with the income and can be reused within your account. |
| Debt entries | Optionally mark an income or expense as debt by selecting one person in the directory. Use income for money you receive and expense for money you send, including partial repayments. The ledger shows the person next to each debt entry. |
| People and users | Search, create, and delete records through the web app. |
| Persistent sign-in | Resume a session after refreshing or reopening the browser. Sign-out revokes the session. |
| Structured logging | Trace requests and sessions across the API using terminal output and daily files. |
| Local demo and releases | Start the app and PostgreSQL with Docker Compose. GitHub Actions checks pushes and publishes tagged releases. |

## Start the local demo

Create the database password once from the project root.

```sh
(
  umask 077
  mkdir -p .secrets
  set -C
  { printf 'ECONOMIST_DB_PASSWORD='; openssl rand -hex 32; } > .secrets/demo.env
)
```

Start the app.

```sh
docker compose --env-file .secrets/demo.env up --build
```

Open [http://localhost:8088](http://localhost:8088). Sign in with **demo** / **economist-demo**. Use sample data. Docker keeps the database between runs.

The [Docker and CI/CD guide](docs/ci-cd.md) explains how to repeat this setup, run checks, and publish a release. The [API guide](apps/api/README.md) covers logging and sessions.
