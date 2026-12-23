#!/usr/bin/env bash
set -euo pipefail

# Defaults (can be overridden by flags or environment variables)
HOST="${DEPLOY_HOST:-}"
SSH_KEY="${SSH_KEY:-}"
SSH_PORT="${SSH_PORT:-22}"
REMOTE_DIR="${REMOTE_DIR:-/opt/ecommerce}"
ENV_FILE="${ENV_FILE:-.env}"
COMPOSE_FILE="${COMPOSE_FILE:-compose.prod.yaml}"
IMAGE_TAG="${IMAGE_TAG:-latest}"
GHCR_USER="${GHCR_USER:-}"
GHCR_TOKEN="${GHCR_TOKEN:-}"

usage() {
  cat <<EOF
Usage: $(basename "$0") [options] <user@host>

Copies a local .env and compose file to a remote host via scp/ssh,
pulls images from GHCR, and starts the stack with docker compose.

Options:
  -i, --key <path>       SSH private key path
  -p, --port <port>      SSH port (default: ${SSH_PORT})
  -d, --dir <path>       Remote directory (default: ${REMOTE_DIR})
  -e, --env <path>       Local env file (default: ${ENV_FILE})
  -c, --compose <path>   Local compose file (default: ${COMPOSE_FILE})
  -t, --tag <tag>        GHCR image tag to deploy (default: ${IMAGE_TAG})
  -h, --help             Show this help message

Environment variables (optional):
  GHCR_USER              GitHub username for private GHCR images
  GHCR_TOKEN             GitHub PAT (read:packages) for private GHCR images
  WEB_IMAGE              Override web image name
  NOTIFICATION_IMAGE     Override notification image name

Example:
  $(basename "$0") -i ~/.ssh/id_ed25519 -e .env.prod -t v1.0.0 ubuntu@203.0.113.10
  GHCR_USER=tharunn0 GHCR_TOKEN=ghp_xxx $(basename "$0") ubuntu@203.0.113.10
EOF
}

# Parse arguments
while [[ $# -gt 0 ]]; do
  case "$1" in
    -i|--key)
      SSH_KEY="$2"
      shift 2
      ;;
    -p|--port)
      SSH_PORT="$2"
      shift 2
      ;;
    -d|--dir)
      REMOTE_DIR="$2"
      shift 2
      ;;
    -e|--env)
      ENV_FILE="$2"
      shift 2
      ;;
    -c|--compose)
      COMPOSE_FILE="$2"
      shift 2
      ;;
    -t|--tag)
      IMAGE_TAG="$2"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    -*)
      echo "Error: Unknown option: $1" >&2
      usage
      exit 1
      ;;
    *)
      if [[ -n "$HOST" ]]; then
        echo "Error: Multiple hosts specified ('$HOST' and '$1')" >&2
        exit 1
      fi
      HOST="$1"
      shift
      ;;
  esac
done

# Validate inputs
if [[ -z "$HOST" ]]; then
  echo "Error: Target host (<user@host>) is required." >&2
  usage
  exit 1
fi

if [[ ! -f "$ENV_FILE" ]]; then
  echo "Error: Env file not found: $ENV_FILE" >&2
  exit 1
fi

if [[ ! -f "$COMPOSE_FILE" ]]; then
  echo "Error: Compose file not found: $COMPOSE_FILE" >&2
  exit 1
fi

if [[ -n "$SSH_KEY" && ! -f "$SSH_KEY" ]]; then
  echo "Error: SSH key not found: $SSH_KEY" >&2
  exit 1
fi

if [[ -n "$GHCR_TOKEN" && -z "$GHCR_USER" ]]; then
  echo "Error: GHCR_USER must be set when GHCR_TOKEN is provided." >&2
  exit 1
fi

# Build SSH/SCP option arrays
SSH_OPTS=(-p "$SSH_PORT")
SCP_OPTS=(-P "$SSH_PORT")
if [[ -n "$SSH_KEY" ]]; then
  SSH_OPTS+=(-i "$SSH_KEY")
  SCP_OPTS+=(-i "$SSH_KEY")
fi

echo "==> Preparing remote directory '$REMOTE_DIR' on $HOST..."
ssh "${SSH_OPTS[@]}" "$HOST" "mkdir -p '$REMOTE_DIR'"

echo "==> Copying '$ENV_FILE' and '$COMPOSE_FILE' to $HOST:$REMOTE_DIR/..."
scp "${SCP_OPTS[@]}" "$ENV_FILE" "$HOST:$REMOTE_DIR/.env"
scp "${SCP_OPTS[@]}" "$COMPOSE_FILE" "$HOST:$REMOTE_DIR/compose.yaml"

# Login to GHCR on remote host if credentials are provided
if [[ -n "$GHCR_TOKEN" ]]; then
  echo "==> Logging into ghcr.io on $HOST..."
  printf '%s\n' "$GHCR_TOKEN" | ssh "${SSH_OPTS[@]}" "$HOST" "docker login ghcr.io -u '$GHCR_USER' --password-stdin"
fi

# Build optional image overrides for remote compose command
REMOTE_ENV="IMAGE_TAG='$IMAGE_TAG'"
if [[ -n "${WEB_IMAGE:-}" ]]; then
  REMOTE_ENV+=" WEB_IMAGE='$WEB_IMAGE'"
fi
if [[ -n "${NOTIFICATION_IMAGE:-}" ]]; then
  REMOTE_ENV+=" NOTIFICATION_IMAGE='$NOTIFICATION_IMAGE'"
fi

echo "==> Pulling images (tag: $IMAGE_TAG) and starting services on $HOST..."
ssh "${SSH_OPTS[@]}" "$HOST" "set -euo pipefail
  cd '$REMOTE_DIR'
  chmod 600 .env
  $REMOTE_ENV docker compose pull
  $REMOTE_ENV docker compose up -d --remove-orphans
  docker compose ps"

echo "==> Deployment complete!"
