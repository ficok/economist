# Docker and CI/CD

Economist has a React frontend, a Go API, and a PostgreSQL database. The frontend and API are packaged in one Docker image and served from the same address. The database runs in a separate container. Compose starts them together, and GitHub Actions checks changes and publishes versioned images.

## Start from a fresh checkout

Install Docker with the Compose plugin and make sure the Docker daemon is running. The shell commands below use a POSIX shell and OpenSSL. On Windows, use WSL with Docker integration.

Create the local database password once from the project root.

```sh
(
  umask 077
  mkdir -p .secrets
  set -C
  { printf 'ECONOMIST_DB_PASSWORD='; openssl rand -hex 32; } > .secrets/demo.env
)
```

`umask 077` makes the new file readable and writable only by its owner. `set -C` prevents an accidental overwrite. Keep that file while reusing the database volume. PostgreSQL initializes its password when it creates the database, so replacing the file alone does not change the stored password.

```sh
docker compose --env-file .secrets/demo.env up --build
```

Open [http://localhost:8088](http://localhost:8088) and sign in as `demo` with password `economist-demo`. This account is seeded for local evaluation. Use sample data. PostgreSQL data persists in a named Docker volume.

Press Ctrl+C to stop an attached run. Use `docker compose --env-file .secrets/demo.env up -d` to run in the background, `docker compose --env-file .secrets/demo.env logs -f app` to watch app logs, and `docker compose --env-file .secrets/demo.env down` to stop and remove the containers. To delete the local database and start fresh, run `docker compose --env-file .secrets/demo.env down -v`. That command removes the volume and its data.

## Understand the Docker files

| File | What it does |
|---|---|
| [`Dockerfile`](../Dockerfile) | Builds React with Node and the API with Go, then copies the outputs and migration tools into the final image. Node and the Go compiler are only needed during the build. |
| [`compose.yaml`](../compose.yaml) | Starts the official PostgreSQL image and the app, gives the database a named volume, and publishes the app on the host loopback interface. |
| [`infra/demo/entrypoint.sh`](../infra/demo/entrypoint.sh) | Reads the database password, applies pending Goose migrations, seeds the demo account when requested, and starts the app. The migrations and app run as an unprivileged user. |
| [`infra/demo/seed.sql`](../infra/demo/seed.sql) | Inserts the demo user if the username is absent, so restarting keeps existing records and account changes. |
| [`.dockerignore`](../.dockerignore) | Keeps local secrets, dependencies, and build outputs out of the Docker build context. |

Compose waits until PostgreSQL reports healthy before starting the app container. The startup script runs migrations before accepting browser requests. The Go server serves the built React files and routes `/api` to the API. This is why the frontend can use relative API URLs and the existing session cookie works on localhost. [Docker Compose startup order](https://docs.docker.com/compose/how-tos/startup-order/)

### Configuration and secrets

The database hostname, port, and `APP_ORIGIN` are ordinary configuration in `compose.yaml`. The database password stays in the Git-ignored `.secrets/demo.env` file. The `--env-file` flag loads it into Compose. The `secrets` section delivers it to the two services as an owner-readable file at `/run/secrets/db_password`. This avoids a host bind mount and lets Compose set permissions on the container copy. PostgreSQL reads it with `POSTGRES_PASSWORD_FILE`. The app startup script reads it and passes it to the PostgreSQL clients through `PGPASSWORD` at runtime. The password is absent from the image, connection URL, and Compose environment configuration. The local source is a plaintext file, so its host permissions still matter. [Docker Compose secrets](https://docs.docker.com/compose/how-tos/use-secrets/)

Only the app port is published. If 8088 is busy, set `DEMO_PORT=8090` when starting Compose and open `http://localhost:8090`. Use `localhost` in the browser so the request origin matches the API's setting.

## Understand the GitHub workflow

[`.github/workflows/ci.yml`](../.github/workflows/ci.yml) has two jobs. A **runner** is the machine GitHub provides to execute a job.

1. **Checks run on each push.** GitHub starts a disposable PostgreSQL service. Goose applies the schema before Go vet and the race-enabled tests run. The frontend installs from the lockfile with `npm ci`, then lints and builds. The workflow sets `TEST_DB_URL` so the database tests actually run.
2. **Publishing runs only for passing version tags beginning with `v`.** The release job depends on the checks. It builds the Dockerfile and pushes the image to GitHub Container Registry under the Git tag, using the job's built-in `GITHUB_TOKEN` with `packages: write`.

To repeat the checks locally, open the workflow and run the web commands from `apps/web`. For the API, point `TEST_DB_URL` at a disposable PostgreSQL database, then run the migration and Go test commands from `apps/api`. The tests insert and delete records, so use a database reserved for testing.

When the documentation generator is added, give its job `needs: checks` so it runs only after the checks pass. The README and this guide are maintained directly in Git today.

## Publish and try a release

When you are ready to publish, tag the commit you want to release and push the tag. For example:

```sh
git tag v1.0.0
git push origin v1.0.0
```

Watch the run in GitHub's **Actions** tab. The image for that example will be `ghcr.io/ficok/economist:v1.0.0`. In GitHub package settings, make the package public after its first successful publication if recruiters should be able to pull it anonymously. Repository and package visibility are separate. [GitHub’s image publishing guide](https://docs.github.com/en/actions/tutorials/publish-packages/publish-docker-images) · [Package visibility](https://docs.github.com/en/packages/learn-github-packages/configuring-a-packages-access-control-and-visibility)

A recruiter needs the Compose file and the one-time local password setup above. They can then pull and run the released app image.

```sh
export ECONOMIST_IMAGE=ghcr.io/ficok/economist:v1.0.0
docker compose --env-file .secrets/demo.env pull
docker compose --env-file .secrets/demo.env up --no-build
```

The workflow publishes Linux AMD64 images. On ARM, Docker needs AMD64 emulation for the release image. Building from source with Compose uses the local machine's architecture.

## Recreate this for another app

Start with a Dockerfile that builds and runs the web application. Add a Compose file with the app, a database service, and a volume. Set startup order using database health, and make migrations and demo seeding safe to run again. Verify on an empty database, then stop and restart to check persistence. Once that works, copy the workflow pattern, replace the language and database commands with your own, and keep publishing behind both passing checks and a release tag. Update the image source label and the registry path in your README.
