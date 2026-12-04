#!/usr/bin/env bash
#
# ==============================================================================
# CREATE TEST ACCOUNTS FOR THE APP ON YOUR COMPUTER
# ==============================================================================
#
# A new copy of the app has no accounts you can log in with. This script makes:
#
#   Counselor:  counselor@local.test
#   Student:    student@local.test     (assigned to the counselor above)
#   Password:   Password123!           (the same for both)
#
# These are made-up accounts in a private database on your computer. The script
# does not change the live website or its real users, and sends no emails.
#
# You don't need to edit this file. Follow the steps below in order.
#
# HOW TO RUN THE COMMANDS
#   - Open a terminal: "Terminal" on Mac or Linux. On Windows, first install WSL
#     (https://learn.microsoft.com/windows/wsl/install), then open "Ubuntu" and
#     use it for every step, including the installs and the project download.
#   - Type "cd " (with the space), then the location of the project folder, and
#     press Enter. This is the folder that contains SETUP.md. For example:
#         cd ~/Documents/inspirate-consulting
#   - Start each step in that folder. If you open a new terminal window, do the
#     "cd" step again.
#   - Copy commands one line at a time, without the "#" at the start, and press
#     Enter after each one.
#
# ------------------------------------------------------------------------------
# STEP 1: Install what you need (first time only)
# ------------------------------------------------------------------------------
#   - Follow sections 1 and 2 of SETUP.md (in the project folder), then come
#     back here. Don't continue to its later sections.
#   - Install jq: https://jqlang.org/download/
#   - Check that these are installed:
#         make --version
#         curl --version
#     If either is "not found": on Mac, run "xcode-select --install". On Ubuntu
#     or WSL, run "sudo apt install make curl".
#
#   More about the database: backend/internal/supabase/README.md
#   (Its "Applying Migrations to Prod" section changes the live database. You
#   don't need it here.)
#
# ------------------------------------------------------------------------------
# STEP 2: Start the database (each time you restart your computer)
# ------------------------------------------------------------------------------
# Open Docker and wait until it says it is running. Then run:
#
#         cd backend
#         make db-start
#         cd ..
#
# The first time can take several minutes while it downloads files. It is ready
# when you see "Supabase is running!".
#
# If you downloaded a newer version of the project, also update the database.
# This doesn't erase the whole database, but some updates change or remove saved
# information. If your local data matters, ask a developer before doing this:
#
#         cd backend/internal/supabase
#         supabase migration up
#         cd ../../..
#
# ------------------------------------------------------------------------------
# STEP 3: Run this script
# ------------------------------------------------------------------------------
#
#         bash backend/scripts/create-local-users.sh
#
# When you see "Local users are ready", the accounts have been created. This
# script needs no exported variables or settings file; the app does (step 4).
#
# ------------------------------------------------------------------------------
# STEP 4: Create the app's settings file (first time only)
# ------------------------------------------------------------------------------
# The settings ("environment variables") are kept in a file named ".env" in the
# project folder. Files starting with "." are often hidden, so you may not see it.
#
# If someone already set up this computer, ask them before changing .env, and
# save a copy. It may contain settings for the live website. Also ask if there
# is a backend/.env file: if there is, the app uses it instead.
#
#   a) Create the file. This won't replace one that already exists:
#
#         cp -n .env.example .env
#
#   b) Show your local keys:
#
#         cd backend/internal/supabase
#         supabase status -o env
#         cd ../../..
#
#   c) Open the file in a simple text editor:
#
#         nano .env
#
#      Fill in or change these lines. Leave out the "#", and don't put spaces
#      around "=". Don't add any of these names a second time:
#
#         DB_HOST=127.0.0.1
#         DB_PORT=54322
#         DB_USER=postgres
#         DB_PASSWORD=postgres
#         DB_NAME=postgres
#         DB_SSLMODE=disable
#         SUPABASE_URL=http://127.0.0.1:54321
#         SUPABASE_ANON_KEY=        <- paste the ANON_KEY value from (b)
#         SUPABASE_SERVICE_ROLE_KEY=   <- paste the SERVICE_ROLE_KEY value from (b)
#
#      For the last two lines, replace everything after "=" with the key,
#      including the arrow and note. Leave other lines alone, but don't set
#      TEST_MODE=true because it turns off the app's normal login checks.
#
#      To save and close: press Ctrl+O, Enter, then Ctrl+X.
#
# Keep .env private: don't email it or upload it anywhere.
#
# You don't need to "export" anything: "make dev" in step 5 does it for you.
# (Developers starting the backend without make must first run this in the same
# terminal, from the project folder:  set -a; source .env; set +a )
#
# ------------------------------------------------------------------------------
# STEP 5: Start the app and log in
# ------------------------------------------------------------------------------
# If the app is already running, skip to the login page below. If you just
# changed .env, restart the backend first (window 1).
#
# Otherwise, open two terminal windows and go to the project folder in each.
# Keep both open while you use the app.
#
#   Window 1 (backend):           Window 2 (frontend, the pages you see):
#         cd backend                    cd frontend
#         make dev                      bun run dev
#
# Open http://localhost:5173 in your browser, or the address shown in window 2
# if it's different. Log in with an account from the top of this file. To switch
# accounts, log out first or use a private browser window.
#
# To stop the app, press Ctrl+C in both windows. To stop the database, run these
# from the project folder (your data is kept):
#
#         cd backend
#         make db-stop
#         cd ..
#
# ------------------------------------------------------------------------------
# RUNNING IT AGAIN
# ------------------------------------------------------------------------------
# You can run step 3 again at any time. It won't create duplicate accounts, but
# it will change both passwords back to the one above.
#
# WARNING: "make db-reset" and "supabase db reset" erase ALL data in the database
# on your computer. If you use either one, repeat step 3 afterward.
#
# ------------------------------------------------------------------------------
# OPTIONAL: CHOOSE YOUR OWN LOGIN DETAILS
# ------------------------------------------------------------------------------
# Put any of these before the step 3 command, all on one line: COUNSELOR_EMAIL,
# COUNSELOR_NAME, STUDENT_EMAIL, STUDENT_NAME, PASSWORD. For example:
#
#         STUDENT_EMAIL='sam@example.com' STUDENT_NAME='Sam' bash backend/scripts/create-local-users.sh
#
# Put single quotes around each value, and don't use a single quote inside one.
# Passwords need at least 6 characters. Use the same details each time you run
# it; anything you leave out uses the default.
#
# A new email adds an account and doesn't remove the old one. If the email is
# already in use, that account's password changes, but its name stays the same.
#
# ------------------------------------------------------------------------------
# IF SOMETHING GOES WRONG
# ------------------------------------------------------------------------------
# Fix the problem, then run step 3 again. It's safe even if it stopped partway.
#
#   "No such file or directory"
#       Go back to the project folder (see HOW TO RUN THE COMMANDS).
#   "'...' is required but not installed"
#       Install that program (step 1), then open a new terminal window.
#   "local Supabase isn't running" or "Docker is not running"
#       Open Docker, wait until it's running, then repeat step 2.
#   "refusing to run against a non-local Supabase"
#       This safety check protects the live website. Don't remove it. Ask a
#       developer for help.
#   "already belongs to a counselor" or "already belongs to a student"
#       That email is used by the other type of account. Choose a different one.
#   'relation "..." does not exist' or 'column "..." does not exist'
#       The database needs updating. Run the update commands in step 2.
#   The script worked, but you can't log in
#       Check that both windows in step 5 are still running. Check .env (step 4),
#       then press Ctrl+C in window 1 and run "make dev" again. If there's a
#       backend/.env file, ask whoever set it up to check it too.
#   Something else
#       Send a developer the full error message, but not .env or the keys from
#       step 4.
#
# ==============================================================================
# You can stop reading here. The rest of this file is the script itself.
# ==============================================================================
set -euo pipefail

COUNSELOR_EMAIL="${COUNSELOR_EMAIL:-counselor@local.test}"
COUNSELOR_NAME="${COUNSELOR_NAME:-Local Counselor}"
STUDENT_EMAIL="${STUDENT_EMAIL:-student@local.test}"
STUDENT_NAME="${STUDENT_NAME:-Local Student}"
PASSWORD="${PASSWORD:-Password123!}"

SUPABASE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../internal/supabase" && pwd)"

die() {
  echo "Error: $*" >&2
  exit 1
}

for cmd in supabase docker curl jq; do
  command -v "$cmd" >/dev/null 2>&1 || die "'$cmd' is required but not installed"
done

# Supabase stores emails in lowercase
COUNSELOR_EMAIL="$(printf '%s' "$COUNSELOR_EMAIL" | tr '[:upper:]' '[:lower:]')"
STUDENT_EMAIL="$(printf '%s' "$STUDENT_EMAIL" | tr '[:upper:]' '[:lower:]')"
[ "$COUNSELOR_EMAIL" != "$STUDENT_EMAIL" ] || die "the counselor and student need different emails"

# ------------------------
# Connect to local Supabase
# ------------------------
# Settings come from the running local stack, never from .env, which may point
# at a hosted project.
status="$(cd "$SUPABASE_DIR" && supabase status -o env 2>/dev/null)" ||
  die "local Supabase isn't running. Start it with 'make db-start' from backend/"

status_value() {
  printf '%s\n' "$status" | sed -n "s/^$1=\"\{0,1\}\([^\"]*\)\"\{0,1\}$/\1/p"
}

API_URL="$(status_value API_URL)"
SERVICE_ROLE_KEY="$(status_value SERVICE_ROLE_KEY)"
[ -n "$API_URL" ] && [ -n "$SERVICE_ROLE_KEY" ] ||
  die "couldn't read API_URL and SERVICE_ROLE_KEY from 'supabase status'"

[[ "$API_URL" =~ ^https?://(127\.0\.0\.1|localhost)(:[0-9]+)?/?$ ]] ||
  die "refusing to run against a non-local Supabase: $API_URL"
API_URL="${API_URL%/}"

project_id="$(sed -n 's/^project_id *= *"\(.*\)".*/\1/p' "$SUPABASE_DIR/config.toml")"
DB_CONTAINER="supabase_db_${project_id}"

# Reads SQL from stdin. Pass values as -v name=value and use them as :'name'.
run_sql() {
  docker exec -i "$DB_CONTAINER" \
    psql -U postgres -d postgres -v ON_ERROR_STOP=1 -qAt "$@"
}

# auth_api METHOD PATH JSON
auth_api() {
  local response code body
  response="$(curl -sS -X "$1" "$API_URL/auth/v1$2" \
    -H "apikey: $SERVICE_ROLE_KEY" \
    -H "Authorization: Bearer $SERVICE_ROLE_KEY" \
    -H "Content-Type: application/json" \
    --data-binary "$3" \
    -w $'\n%{http_code}')" || die "couldn't reach Supabase Auth at $API_URL"
  code="${response##*$'\n'}"
  body="${response%$'\n'*}"
  [ "$code" = 200 ] || die "Supabase Auth $1 $2 returned $code: $body"
  printf '%s' "$body"
}

# ------------------------
# Helpers
# ------------------------
# Stops if the email already belongs to a user with the other role.
check_role() {
  local email="$1" other_table="$2" conflict
  conflict="$(run_sql -v email="$email" -v other="$other_table" <<'SQL'
SELECT 1 FROM public.users u JOIN public.:"other" p ON p.user_id = u.id
WHERE u.email = :'email' LIMIT 1;
SQL
)"
  [ -z "$conflict" ] || die "$email already belongs to a $other_table"
}

# Creates or updates the Supabase login and prints its id.
# The backend reads the role from app_metadata.
upsert_auth_user() {
  local email="$1" role="$2" id payload
  id="$(run_sql -v email="$email" <<'SQL'
SELECT id FROM auth.users WHERE email = :'email' AND NOT is_sso_user;
SQL
)"
  payload="$(jq -n --arg email "$email" --arg password "$PASSWORD" --arg role "$role" \
    '{email: $email, password: $password, email_confirm: true, app_metadata: {role: $role}}')"

  if [ -n "$id" ]; then
    auth_api PUT "/admin/users/$id" "$payload" >/dev/null
  else
    id="$(auth_api POST "/admin/users" "$payload" | jq -er '.id')"
  fi
  printf '%s' "$id"
}

# Logs in for real, so a broken account fails here and not in the browser.
verify_login() {
  local email="$1" role="$2" payload actual
  payload="$(jq -n --arg email "$email" --arg password "$PASSWORD" \
    '{email: $email, password: $password}')"
  actual="$(auth_api POST "/token?grant_type=password" "$payload" | jq -r '.user.app_metadata.role')"
  [ "$actual" = "$role" ] || die "$email logged in with role '$actual', expected '$role'"
}

# ------------------------
# Create the accounts
# ------------------------
check_role "$COUNSELOR_EMAIL" student
check_role "$STUDENT_EMAIL" counselor

echo "Creating Supabase logins..."
counselor_auth_id="$(upsert_auth_user "$COUNSELOR_EMAIL" counselor)"
student_auth_id="$(upsert_auth_user "$STUDENT_EMAIL" student)"

echo "Creating user, counselor and student rows..."
# reset_time stays NULL: any other value sends the user to the claim-account page.
# gpa and graduation_year are always set, since older schemas require them.
run_sql \
  -v c_email="$COUNSELOR_EMAIL" -v c_name="$COUNSELOR_NAME" -v c_auth="$counselor_auth_id" \
  -v s_email="$STUDENT_EMAIL" -v s_name="$STUDENT_NAME" -v s_auth="$student_auth_id" \
  -v grad_year="$(($(date +%Y) + 1))" <<'SQL'
BEGIN;

INSERT INTO public.users (name, email, supabase_id, reset_time)
VALUES (:'c_name', :'c_email', :'c_auth', NULL),
       (:'s_name', :'s_email', :'s_auth', NULL)
ON CONFLICT (email) WHERE email <> 'useremail@placeholder.invalid'
DO UPDATE SET supabase_id = EXCLUDED.supabase_id, reset_time = NULL, updated_at = NOW();

INSERT INTO public.counselor (user_id)
SELECT u.id FROM public.users u
WHERE u.email = :'c_email'
  AND NOT EXISTS (SELECT 1 FROM public.counselor c WHERE c.user_id = u.id);

INSERT INTO public.student (user_id, graduation_year, gpa, review_balance, counselor_id)
SELECT u.id, :'grad_year'::smallint, 3.80, 3, c.id
FROM public.users u
CROSS JOIN public.counselor c
JOIN public.users cu ON cu.id = c.user_id
WHERE u.email = :'s_email'
  AND cu.email = :'c_email'
  AND NOT EXISTS (SELECT 1 FROM public.student s WHERE s.user_id = u.id);

-- An existing student keeps their counselor, if they have one
UPDATE public.student s
SET counselor_id = c.id, updated_at = NOW()
FROM public.users u, public.counselor c
JOIN public.users cu ON cu.id = c.user_id
WHERE s.user_id = u.id
  AND u.email = :'s_email'
  AND cu.email = :'c_email'
  AND s.counselor_id IS NULL;

COMMIT;
SQL

echo "Checking that both accounts can log in..."
verify_login "$COUNSELOR_EMAIL" counselor
verify_login "$STUDENT_EMAIL" student

cat <<DONE

Local users are ready:
  Counselor: $COUNSELOR_EMAIL
  Student:   $STUDENT_EMAIL
  Password:  $PASSWORD

Log in at http://localhost:5173
DONE
