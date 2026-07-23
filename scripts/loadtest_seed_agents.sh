#!/usr/bin/env bash
#
# loadtest_seed_agents.sh - seed N throwaway agent credentials for the loadgen
# fake-agent harness (cmd/loadgen).
#
# For each agent it inserts:
#   1. an agent_configurations row (agent_id + minimal fields) -- REQUIRED first
#      because agent_credentials.agent_id has a FK to agent_configurations.
#   2. an agent_credentials row (agent_id, jwt_secret, is_revoked=false) with a
#      fresh random per-agent HMAC secret.
# and writes the agent_id -> jwt_secret map to a JSON --secrets-file that the
# loadgen harness reads (loadgen mints per-agent HS256 JWTs from these secrets).
#
# The gateway accepts those JWTs exactly as if it had issued them itself
# (see cmd/gateway/enrollment_service.go ValidateAgentJWT / issueAgentJWT).
#
# SAFETY: refuses to run if the DATABASE_URL points at a database literally
# named "privycs" (the production database). Only ever run this against a
# throwaway/scratch database.
#
# Usage:
#   scripts/loadtest_seed_agents.sh <N> <DATABASE_URL> --secrets-file <path>
#
# Example:
#   scripts/loadtest_seed_agents.sh 500 \
#       'postgres://privycs:pw@localhost:5432/privycs_loadtest?sslmode=disable' \
#       --secrets-file /tmp/loadtest-secrets.json

set -euo pipefail

usage() {
	echo "Usage: $0 <N> <DATABASE_URL> --secrets-file <path>" >&2
	exit 64
}

N=""
DATABASE_URL=""
SECRETS_FILE=""

# Parse args: two positionals (N, DATABASE_URL) plus --secrets-file <path>.
while [ $# -gt 0 ]; do
	case "$1" in
		--secrets-file)
			[ $# -ge 2 ] || usage
			SECRETS_FILE="$2"
			shift 2
			;;
		--secrets-file=*)
			SECRETS_FILE="${1#*=}"
			shift
			;;
		-h|--help)
			usage
			;;
		*)
			if [ -z "$N" ]; then
				N="$1"
			elif [ -z "$DATABASE_URL" ]; then
				DATABASE_URL="$1"
			else
				echo "Unexpected argument: $1" >&2
				usage
			fi
			shift
			;;
	esac
done

[ -n "$N" ] && [ -n "$DATABASE_URL" ] && [ -n "$SECRETS_FILE" ] || usage

case "$N" in
	''|*[!0-9]*)
		echo "N must be a positive integer, got: $N" >&2
		exit 64
		;;
esac
[ "$N" -ge 1 ] || { echo "N must be >= 1" >&2; exit 64; }

# --- Isolation guard: never touch the production database -------------------
# Extract the database name from the DSN: strip scheme+authority, then the
# query string.  postgres://user:pw@host:5432/dbname?sslmode=disable -> dbname
_after_scheme="${DATABASE_URL#*://}"
_path="${_after_scheme#*/}"          # dbname?sslmode=disable  (or dbname)
DB_NAME="${_path%%\?*}"              # dbname
DB_NAME="${DB_NAME%%/*}"            # defensive: drop any trailing path segment

if [ "$DB_NAME" = "privycs" ]; then
	echo "ISOLATION GUARD: DATABASE_URL points at database \"privycs\" (production)." >&2
	echo "Refusing to seed. Use a throwaway/scratch database (e.g. privycs_loadtest)." >&2
	exit 2
fi

if ! command -v psql >/dev/null 2>&1; then
	echo "psql not found on PATH; cannot seed." >&2
	exit 1
fi

echo "Seeding $N loadtest agents into database \"$DB_NAME\"..."

# Build the SQL and the JSON secrets map together so they stay in sync.
SQL_FILE="$(mktemp)"
trap 'rm -f "$SQL_FILE"' EXIT

{
	echo "BEGIN;"
} > "$SQL_FILE"

# Start the JSON map.
printf '{\n' > "$SECRETS_FILE"

i=1
while [ "$i" -le "$N" ]; do
	agent_id="$(printf 'loadtest-agent-%04d' "$i")"
	# 64 hex chars fits agent_credentials.jwt_secret varchar(128).
	secret="$(openssl rand -hex 32)"

	# 1) parent row (FK target). Minimal fields; defaults cover the rest.
	printf "INSERT INTO agent_configurations (agent_id, agent_hostname, location, status) VALUES ('%s', '%s', 'loadtest', 'active') ON CONFLICT (agent_id) DO NOTHING;\n" \
		"$agent_id" "$agent_id" >> "$SQL_FILE"

	# 2) credential row. Re-seeding an existing agent refreshes its secret and
	#    clears any prior revocation so the harness can reuse the same IDs.
	printf "INSERT INTO agent_credentials (agent_id, jwt_secret, is_revoked) VALUES ('%s', '%s', false) ON CONFLICT (agent_id) DO UPDATE SET jwt_secret = EXCLUDED.jwt_secret, is_revoked = false, rotated_at = now();\n" \
		"$agent_id" "$secret" >> "$SQL_FILE"

	# JSON entry (comma on all but the last).
	if [ "$i" -lt "$N" ]; then
		printf '  "%s": "%s",\n' "$agent_id" "$secret" >> "$SECRETS_FILE"
	else
		printf '  "%s": "%s"\n' "$agent_id" "$secret" >> "$SECRETS_FILE"
	fi

	i=$((i + 1))
done

printf '}\n' >> "$SECRETS_FILE"
echo "COMMIT;" >> "$SQL_FILE"

# Apply in a single transaction; ON_ERROR_STOP aborts (and rolls back) on any error.
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -q -f "$SQL_FILE"

# Lock the secrets file down -- it holds live HMAC secrets.
chmod 600 "$SECRETS_FILE"

echo "Seeded $N agents (loadtest-agent-0001 .. loadtest-agent-$(printf '%04d' "$N"))."
echo "Secrets map written to: $SECRETS_FILE"
echo
echo "Run the harness with, e.g.:"
echo "  bin/loadgen --gateway wss://<dev-gateway>:8443/ws/agent \\"
echo "      --secrets-file $SECRETS_FILE --agents $N --scenario ramp"
