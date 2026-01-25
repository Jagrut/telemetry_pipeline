set -euo pipefail
make setup

# Step 2: Create cluster and deploy
make kind-setup

# Step 3: Wait 2 minutes, then test
echo "sleeping for 120 seconds to populate the matrix."
sleep 120
curl http://localhost:8080/health
curl http://localhost:8080/api/v1/gpus
