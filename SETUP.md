# Inspirate Consulting Setup

This guide starts the PostgreSQL database, Go backend, and React frontend on
your computer. Run commands from the repository root unless a step says
otherwise.

## 1. Install the Required Tools

Install these tools before downloading project dependencies:

| Tool | Why it is needed | Check your installation |
| --- | --- | --- |
| [Git](https://git-scm.com/downloads) | Downloads and manages the repository | `git --version` |
| [Go 1.25+](https://go.dev/doc/install) | Builds and runs the backend | `go version` |
| [Bun](https://bun.sh/docs/installation) | Installs and runs the frontend | `bun --version` |
| [Docker](https://docs.docker.com/get-docker/) | Runs the local Supabase services | `docker --version` |
| [Docker Compose](https://docs.docker.com/compose/install/) | Runs the app in containers when desired | `docker compose version` |
| [Supabase CLI](https://supabase.com/docs/guides/local-development/cli/getting-started) | Manages the local database and migrations | `supabase --version` |

Start Docker before running any Supabase command.

Huma, Fiber, pgx, React, Vite, Orval, and the other code libraries do **not**
need to be installed globally. The next step downloads the versions used in
this project.

## 2. Install Project Dependencies

Install the backend dependencies from `backend/go.mod` and `backend/go.sum`:

```sh
cd backend
go mod download
cd ..
```

Install the frontend dependencies from `frontend/package.json` and
`frontend/bun.lock`:

```sh
cd frontend
bun install --frozen-lockfile
cd ..
```

## 3. Configure Environment Variables

Create your local environment file:

```sh
cp -n .env.example .env   # does not replace an existing .env
```

The backend requires values for:

- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, and `DB_NAME`
- `SUPABASE_URL`, `SUPABASE_ANON_KEY`, and `SUPABASE_SERVICE_ROLE_KEY`

The example file also contains optional application URLs and database settings.
Never commit `.env`; it contains credentials.

For local development, use these values:

```sh
DB_HOST=127.0.0.1
DB_PORT=54322
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=postgres
DB_SSLMODE=disable
SUPABASE_URL=http://127.0.0.1:54321
```

After starting the database in step 4, run `supabase status -o env` from
`backend/internal/supabase`. Copy `ANON_KEY` to `SUPABASE_ANON_KEY` and
`SERVICE_ROLE_KEY` to `SUPABASE_SERVICE_ROLE_KEY`.

The Go application does not load `.env` itself. Step 5 shows how to load it.

Leave `TEST_MODE` unset. Setting it to `true` turns off the normal login checks,
so anyone who can reach the backend can use protected endpoints. It is only for
developers testing the API on their own computer. Never use it in a deployed
environment.

## 4. Start the Local Database

Supabase runs PostgreSQL and its supporting services in Docker:

```sh
cd backend/internal/supabase
supabase start
supabase migration up
supabase status -o env
cd ../../..
```

`supabase migration up` applies any new migrations without resetting the
database. A migration can still change or remove data, so review new migrations
first if your local data matters. Open Supabase Studio at
[http://127.0.0.1:54323](http://127.0.0.1:54323) to inspect local tables.

> **Warning:** `supabase db reset` and `make db-reset` erase **all** local data,
> including login accounts, then rebuild the database from the migrations and
> seed files. You don't need either one for normal setup.

See the [Supabase guide](backend/internal/supabase/README.md) before creating or
deploying migrations.

## 5. Run the Application

Use two terminal windows so the backend and frontend can keep running together.

### Terminal 1: Backend

From the repository root, load `.env` and start the backend:

```sh
set -a
source .env
set +a
cd backend
go run ./cmd
```

If you have `make`, you can run `make dev` from `backend` instead. It loads the
settings for you, using `backend/.env` if it exists and the root `.env` if not.

The API listens on [http://localhost:8080](http://localhost:8080) by default.
Huma's interactive API documentation is available at
[http://localhost:8080/docs](http://localhost:8080/docs).

### Terminal 2: Frontend

```sh
cd frontend
bun run dev
```

Vite prints the frontend URL, normally
[http://localhost:5173](http://localhost:5173).

Stop either development server with `Ctrl+C`. Stop local Supabase from its
directory with `supabase stop`.

### Create Accounts to Log In With

To create a local counselor and student, follow the instructions at the top of
[`create-local-users.sh`](backend/scripts/create-local-users.sh).

## Useful Commands

Run backend commands from `backend`:

```sh
go test ./...       # Run all Go tests
go fmt ./...        # Format Go code
go mod tidy         # Update dependency metadata after imports change
```

Run frontend commands from `frontend`:

```sh
bun run dev         # Start the Vite development server
bun run build       # Type-check and create a production build
bun run lint        # Run ESLint
bunx orval          # Regenerate API types, request functions, and mocks
```

Run the full application in development containers from the repository root:

```sh
docker compose up --build
docker compose down
```

The Compose backend reads the root `.env` file. The Supabase database must
already be running and `DB_HOST` must be reachable from the backend container.

## Common Problems

- **The backend reports a missing environment variable:** load `.env` in the
	same terminal before `go run ./cmd`, as shown in step 5.
- **The backend cannot connect to PostgreSQL:** make sure Docker is running,
	check `supabase status`, and compare its values with `.env`.
- **No tables appear in Studio:** run `supabase migration up` from
	`backend/internal/supabase`, check the output for errors, and refresh Studio.
	As a last resort, `supabase db reset` rebuilds the database but erases all
	local data.
- **Supabase rejects keys in `config.toml`:** update the Supabase CLI. Older CLI
	versions may not understand a config generated by a newer version.
- **A port is already in use:** stop the process using ports `8080`, `5173`, or
	the Supabase ports shown by `supabase status`.