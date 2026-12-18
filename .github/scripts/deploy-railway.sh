set -euo pipefail

: "${RAILWAY_TOKEN:?Set RAILWAY_TOKEN in the production environment secrets}"
: "${IMAGE_DIGEST:?Missing image digest}"

deployment() {
  railway deployment list --service "$1" --environment production --limit 1 --json |
    jq -er '.[0] | [.id, .status, (.meta.imageDigest // "-")] | @tsv'
}

deploy() {
  local service=$1 previous id status digest deadline
  read -r previous _ < <(deployment "$service")
  railway redeploy --from-source --environment production --service "$service" --yes
  deadline=$((SECONDS + 300))
  while (( SECONDS < deadline )); do
    read -r id status digest < <(deployment "$service")
    if [[ "$id" != "$previous" ]]; then
      case "$status" in
        SUCCESS)
          if [[ "$digest" != "$IMAGE_DIGEST" ]]; then
            echo "::error::$service deployed $digest instead of $IMAGE_DIGEST"
            return 1
          fi
          echo "$service is running $digest"
          return 0
          ;;
        FAILED|CRASHED|REMOVED|SKIPPED|CANCELED)
          echo "::error::$service deployment $id ended with $status"
          return 1
          ;;
      esac
    fi
    sleep 5
  done
  echo "::error::Timed out waiting for $service"
  return 1
}

for service in web worker scheduler reverb; do
  deploy "$service"
done
