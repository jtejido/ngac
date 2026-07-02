#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
COMPOSE_FILE="${ROOT_DIR}/compose.integration.yaml"

export NGAC_MYSQL_TEST_DSN="${NGAC_MYSQL_TEST_DSN:-ngac:ngac@tcp(127.0.0.1:3306)/ngac_test?charset=utf8mb4&parseTime=True&loc=Local}"
export NGAC_POSTGRES_TEST_DSN="${NGAC_POSTGRES_TEST_DSN:-host=127.0.0.1 user=ngac password=ngac dbname=ngac_test port=5432 sslmode=disable}"
export NGAC_NEO4J_TEST_URI="${NGAC_NEO4J_TEST_URI:-neo4j://127.0.0.1:7687}"
export NGAC_NEO4J_TEST_USER="${NGAC_NEO4J_TEST_USER:-neo4j}"
export NGAC_NEO4J_TEST_PASSWORD="${NGAC_NEO4J_TEST_PASSWORD:-ngacneo4j}"

COMPOSE_PROJECT_NAME="${NGAC_COMPOSE_PROJECT_NAME:-$(basename "${ROOT_DIR}")}"

integration_packages=(
  "./pkg/core/impl/mysql/pap"
  "./pkg/core/impl/mysql/pap/store"
  "./pkg/core/impl/postgres/pap"
  "./pkg/core/impl/postgres/pap/store"
  "./pkg/core/impl/neo4j/embedded/pap"
)

usage() {
  cat <<'EOF'
Usage: scripts/integration.sh <command>

Commands:
  up       Start mysql, postgres, and neo4j with podman compose and wait for readiness
  down     Stop the integration stack and remove volumes
  status   Show container status for the integration stack
  test     Ensure the stack is up, then run all integration-tagged backend tests
EOF
}

compose() {
  podman compose -f "${COMPOSE_FILE}" "$@"
}

service_container() {
  local service="$1"
  local name

  name="$(podman ps -a --filter "label=com.docker.compose.project=${COMPOSE_PROJECT_NAME}" --filter "label=com.docker.compose.service=${service}" --format '{{.Names}}' | head -n1)"
  if [[ -z "${name}" ]]; then
    name="$(podman ps -a --filter "label=io.podman.compose.project=${COMPOSE_PROJECT_NAME}" --filter "label=io.podman.compose.service=${service}" --format '{{.Names}}' | head -n1)"
  fi
  if [[ -z "${name}" ]]; then
    name="$(podman ps -a --filter "name=ngac-${service}" --format '{{.Names}}' | head -n1)"
  fi

  printf '%s\n' "${name}"
}

service_status() {
  local name="$1"
  podman inspect "${name}" --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}'
}

wait_for_service() {
  local service="$1"
  local attempts="${3:-60}"
  local delay="${4:-2}"

  local name=""
  local status=""
  local i
  for ((i = 1; i <= attempts; i++)); do
    name="$(service_container "${service}")"
    if [[ -z "${name}" ]]; then
      sleep "${delay}"
      continue
    fi
    status="$(service_status "${name}" 2>/dev/null || true)"
    if [[ "${status}" == "healthy" || "${status}" == "running" ]]; then
      return 0
    fi
    sleep "${delay}"
  done

  echo "timed out waiting for ${service}" >&2
  return 1
}

up() {
  compose up -d

  wait_for_service "mysql" 60 2
  wait_for_service "postgres" 60 2
  wait_for_service "neo4j" 60 2
}

down() {
  compose down -v
}

status() {
  local service
  for service in mysql postgres neo4j; do
    local name
    name="$(service_container "${service}")"
    if [[ -z "${name}" ]]; then
      printf '%-8s %s\n' "${service}" "missing"
      continue
    fi
    printf '%-8s %s\n' "${service}" "${name}"
    podman ps -a --filter "name=${name}"
  done
}

test_integration() {
  up
  (
    cd "${ROOT_DIR}"
    go test -tags=integration "${integration_packages[@]}" -count=1
  )
}

main() {
  if [[ $# -ne 1 ]]; then
    usage
    exit 1
  fi

  case "$1" in
    up)
      up
      ;;
    down)
      down
      ;;
    status)
      status
      ;;
    test)
      test_integration
      ;;
    *)
      usage
      exit 1
      ;;
  esac
}

main "$@"
