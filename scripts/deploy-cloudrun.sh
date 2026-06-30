#!/usr/bin/env bash
set -euo pipefail

# ───────────────────────────────────────────────────────────
# Deploy citizen-portal-go to Cloud Run
# Usage: ./scripts/deploy-cloudrun.sh [--project PROJECT] [--region REGION]
# ───────────────────────────────────────────────────────────

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_DIR"

# ─── Parse args ────────────────────────────────────────────
PROJECT="${CLOUDSDK_CORE_PROJECT:-$(gcloud config get-value project 2>/dev/null || echo '')}"
REGION="${CLOUDSDK_RUN_REGION:-europe-west1}"
SERVICE_NAME="citizen-portal-go"
IMAGE_TAG="$(date +%Y%m%d-%H%M%S)"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --project) PROJECT="$2"; shift 2 ;;
    --region) REGION="$2"; shift 2 ;;
    *) echo "Unknown: $1"; exit 1 ;;
  esac
done

if [[ -z "$PROJECT" ]]; then
  echo "❌ No project set. Use --project or 'gcloud config set project ...'"
  exit 1
fi

echo "🚀 Deploying $SERVICE_NAME to $REGION in project $PROJECT"

# ─── Enable APIs if needed ─────────────────────────────────
echo "📦 Ensuring required APIs are enabled..."
gcloud services enable \
  run.googleapis.com \
  cloudbuild.googleapis.com \
  secretmanager.googleapis.com \
  artifactregistry.googleapis.com \
  --project="$PROJECT" --quiet

# ─── Create Artifact Registry repo if it doesn't exist ─────
REPO_NAME="cloud-run-source-deploy"
REPO_LOCATION="$REGION"
if ! gcloud artifacts repositories describe "$REPO_NAME" --location="$REPO_LOCATION" --project="$PROJECT" &>/dev/null; then
  echo "📦 Creating Artifact Registry repository..."
  gcloud artifacts repositories create "$REPO_NAME" \
    --repository-format=docker \
    --location="$REPO_LOCATION" \
    --project="$PROJECT" --quiet
fi

IMAGE="$REGION-docker.pkg.dev/$PROJECT/$REPO_NAME/$SERVICE_NAME:$IMAGE_TAG"
IMAGE_LATEST="$REGION-docker.pkg.dev/$PROJECT/$REPO_NAME/$SERVICE_NAME:latest"

# ─── Build ─────────────────────────────────────────────────
echo "🔨 Building Docker image..."
docker build -t "$IMAGE" -t "$IMAGE_LATEST" .

# ─── Push ──────────────────────────────────────────────────
echo "📤 Pushing image..."
docker push "$IMAGE"
docker push "$IMAGE_LATEST"

# ─── Set up secrets if they don't exist ────────────────────
for SECRET in "citizen-portal-db-url" "citizen-portal-jwt-secret"; do
  if ! gcloud secrets describe "$SECRET" --project="$PROJECT" &>/dev/null; then
    echo "🔐 Creating secret $SECRET..."
    echo "placeholder-change-me" | gcloud secrets create "$SECRET" \
      --data-file=- --project="$PROJECT" --quiet
    echo "⚠️  Secret '$SECRET' created with placeholder. Update it via:"
    echo "   echo -n 'real-value' | gcloud secrets versions add '$SECRET' --data-file=-"
  fi
done

# ─── Deploy Cloud Run ──────────────────────────────────────
echo "🌩️  Deploying to Cloud Run..."
gcloud run deploy "$SERVICE_NAME" \
  --image="$IMAGE" \
  --region="$REGION" \
  --platform=managed \
  --allow-unauthenticated \
  --min-instances=0 \
  --max-instances=10 \
  --cpu=1 \
  --memory=256Mi \
  --concurrency=80 \
  --timeout=300 \
  --set-secrets="DATABASE_URL=citizen-portal-db-url:latest" \
  --set-secrets="JWT_SECRET=citizen-portal-jwt-secret:latest" \
  --update-env-vars="ENVIRONMENT=production" \
  --project="$PROJECT" --quiet

# ─── Get URL ───────────────────────────────────────────────
URL=$(gcloud run services describe "$SERVICE_NAME" --region="$REGION" --project="$PROJECT" --format='value(status.url)')
echo ""
echo "✅ Deployed successfully!"
echo "   URL: $URL"
echo "   Health: $URL/api/health"
echo ""
echo "⚡ To set AI keys, run:"
echo "   gcloud run services update $SERVICE_NAME --region=$REGION --update-env-vars=DEEPSEEK_API_KEY=your_key,GEMINI_API_KEY=your_key"
echo ""
echo "📦 To update DB URL secret:"
echo "   echo -n 'postgres://user:pass@host/db' | gcloud secrets versions add citizen-portal-db-url --data-file=-"
