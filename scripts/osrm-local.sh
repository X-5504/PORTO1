#!/usr/bin/env bash
# Overtake — Speed Tracker & Trip Ranking App
# SPDX-License-Identifier: UNLICENSED

set -euo pipefail

IMAGE="${OSRM_IMAGE:-osrm/osrm-backend:latest}"
DATA_DIR="${OSRM_DATA_DIR:-var/osrm}"
PBF_URL="${OSRM_PBF_URL:-}"
PBF_FILE="${OSRM_PBF_FILE:-}"
OSRM_NAME="${OSRM_NAME:-overtake-osrm}"
PORT="${OSRM_PORT:-5000}"

usage() {
  cat <<'USAGE'
Usage:
  scripts/osrm-local.sh download
  scripts/osrm-local.sh prepare
  scripts/osrm-local.sh start
  scripts/osrm-local.sh stop
  scripts/osrm-local.sh test

Environment:
  OSRM_PBF_URL   URL to a .osm.pbf extract, required for download.
  OSRM_PBF_FILE  Local .osm.pbf filename under var/osrm/, inferred after download.

Example:
  OSRM_PBF_URL=https://download.geofabrik.de/asia/indonesia-latest.osm.pbf scripts/osrm-local.sh download
  OSRM_PBF_FILE=indonesia-latest.osm.pbf scripts/osrm-local.sh prepare
  OSRM_PBF_FILE=indonesia-latest.osm.pbf scripts/osrm-local.sh start
USAGE
}

ensure_data_dir() {
  mkdir -p "${DATA_DIR}"
}

infer_pbf_file() {
  if [[ -n "${PBF_FILE}" ]]; then
    echo "${PBF_FILE}"
    return
  fi

  local found
  found="$(find "${DATA_DIR}" -maxdepth 1 -type f -name '*.osm.pbf' -printf '%f\n' | sort | head -n 1 || true)"
  if [[ -z "${found}" ]]; then
    echo "OSRM_PBF_FILE is required because no .osm.pbf file was found in ${DATA_DIR}" >&2
    exit 1
  fi
  echo "${found}"
}

download_extract() {
  ensure_data_dir
  if [[ -z "${PBF_URL}" ]]; then
    echo "OSRM_PBF_URL is required for download." >&2
    exit 1
  fi

  local filename
  filename="$(basename "${PBF_URL}")"
  curl -L --fail --continue-at - --output "${DATA_DIR}/${filename}" "${PBF_URL}"
  echo "Downloaded ${DATA_DIR}/${filename}"
}

prepare_extract() {
  ensure_data_dir
  local file
  file="$(infer_pbf_file)"

  docker run --rm -t -v "${PWD}/${DATA_DIR}:/data" "${IMAGE}" osrm-extract -p /opt/car.lua "/data/${file}"
  docker run --rm -t -v "${PWD}/${DATA_DIR}:/data" "${IMAGE}" osrm-partition "/data/${file%.osm.pbf}.osrm"
  docker run --rm -t -v "${PWD}/${DATA_DIR}:/data" "${IMAGE}" osrm-customize "/data/${file%.osm.pbf}.osrm"
  echo "Prepared ${DATA_DIR}/${file%.osm.pbf}.osrm"
}

start_server() {
  ensure_data_dir
  local file
  file="$(infer_pbf_file)"

  docker rm -f "${OSRM_NAME}" >/dev/null 2>&1 || true
  docker run -d --name "${OSRM_NAME}" -p "${PORT}:5000" -v "${PWD}/${DATA_DIR}:/data" "${IMAGE}" \
    osrm-routed --algorithm mld "/data/${file%.osm.pbf}.osrm"
  echo "OSRM is running at http://localhost:${PORT}"
}

stop_server() {
  docker rm -f "${OSRM_NAME}" >/dev/null 2>&1 || true
  echo "Stopped ${OSRM_NAME}"
}

test_server() {
  curl --fail "http://localhost:${PORT}/route/v1/driving/106.8272,-6.1751;106.8456,-6.2088?overview=false"
  echo
}

case "${1:-}" in
  download)
    download_extract
    ;;
  prepare)
    prepare_extract
    ;;
  start)
    start_server
    ;;
  stop)
    stop_server
    ;;
  test)
    test_server
    ;;
  *)
    usage
    exit 1
    ;;
esac
