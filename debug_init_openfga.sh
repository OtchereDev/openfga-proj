#!/bin/bash

# Debug OpenFGA Setup - Let's see what's going wrong

set -e

OPENFGA_API_URL="http://localhost:8080"

echo "🔍 Debug: Starting OpenFGA Healthcare System initialization..."

# Wait for OpenFGA to be ready
echo "⏳ Waiting for OpenFGA to be ready..."
while ! curl -f $OPENFGA_API_URL/healthz &>/dev/null; do
  echo "   Still waiting for OpenFGA..."
  sleep 2
done
echo "✅ OpenFGA is ready!"

# Load existing config if available
if [ -f "openfga_config.json" ]; then
    STORE_ID=$(jq -r '.store_id' openfga_config.json)
    MODEL_ID=$(jq -r '.model_id' openfga_config.json)
    echo "📁 Using existing store: $STORE_ID"
    echo "📁 Using existing model: $MODEL_ID"
else
    echo "❌ No config file found. Please run the initialization script first."
    exit 1
fi

echo ""
echo "🔍 Debug: Let's check what's in the store..."

# Check if there are any tuples in the store
echo "📋 Checking existing tuples..."
READ_RESPONSE=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/read \
  -H "Content-Type: application/json" \
  -d '{}')

echo "Current tuples in store:"
echo $READ_RESPONSE | jq '.'

echo ""
echo "🔍 Debug: Let's try to write a simple tuple..."

# Write a simple tuple with verbose output
WRITE_RESPONSE=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/write \
  -H "Content-Type: application/json" \
  -d '{
    "writes": [
      {"user": "user:debug-test", "relation": "can_access", "object": "permission:debug"}
    ]
  }')

echo "Write response:"
echo $WRITE_RESPONSE | jq '.'

# Check if the write was successful
if echo $WRITE_RESPONSE | jq -e '.writes' > /dev/null 2>&1; then
    echo "✅ Write operation appears successful"
else
    echo "❌ Write operation failed"
    echo "Full response: $WRITE_RESPONSE"
fi

echo ""
echo "🔍 Debug: Now let's read back what we wrote..."

# Read back the specific tuple
READ_BACK=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/read \
  -H "Content-Type: application/json" \
  -d '{
    "tuple_key": {
      "user": "user:debug-test",
      "relation": "can_access",
      "object": "permission:debug"
    }
  }')

echo "Read back response:"
echo $READ_BACK | jq '.'

echo ""
echo "🔍 Debug: Now let's test the check operation..."

# Test the check operation
CHECK_RESPONSE=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/check \
  -H "Content-Type: application/json" \
  -d '{
    "tuple_key": {
      "user": "user:debug-test",
      "relation": "can_access", 
      "object": "permission:debug"
    }
  }')

echo "Check response:"
echo $CHECK_RESPONSE | jq '.'

ALLOWED=$(echo $CHECK_RESPONSE | jq -r '.allowed')

if [ "$ALLOWED" = "true" ]; then
  echo "✅ Check operation successful!"
else
  echo "❌ Check operation failed!"
  echo "This suggests either:"
  echo "  1. The tuple wasn't written correctly"
  echo "  2. The authorization model doesn't support this pattern"
  echo "  3. There's a timing or consistency issue"
fi

echo ""
echo "🔍 Debug: Let's check the authorization model..."

# Get the current authorization model
MODEL_RESPONSE=$(curl -s -X GET $OPENFGA_API_URL/stores/$STORE_ID/authorization-models/$MODEL_ID)

echo "Authorization model:"
echo $MODEL_RESPONSE | jq '.authorization_model.type_definitions[] | select(.type == "permission")'

echo ""
echo "🔍 Debug: Let's try a different approach - check without model ID..."

# Test check without specifying model ID (should use latest)
CHECK_NO_MODEL=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/check \
  -H "Content-Type: application/json" \
  -d '{
    "tuple_key": {
      "user": "user:debug-test",
      "relation": "can_access", 
      "object": "permission:debug"
    }
  }')

echo "Check without model ID:"
echo $CHECK_NO_MODEL | jq '.'

echo ""
echo "🔍 Debug: Let's test with a simpler tuple pattern..."

# Try a very simple pattern
curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/write \
  -H "Content-Type: application/json" \
  -d '{
    "writes": [
      {"user": "user:alice", "relation": "viewer", "object": "report:123"}
    ]
  }' > /dev/null

SIMPLE_CHECK=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/check \
  -H "Content-Type: application/json" \
  -d '{
    "tuple_key": {
      "user": "user:alice",
      "relation": "viewer", 
      "object": "report:123"
    }
  }')

echo "Simple check (report viewer):"
echo $SIMPLE_CHECK | jq '.'

# Clean up
curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/write \
  -H "Content-Type: application/json" \
  -d '{
    "deletes": [
      {"user": "user:debug-test", "relation": "can_access", "object": "permission:debug"},
      {"user": "user:alice", "relation": "viewer", "object": "report:123"}
    ]
  }' > /dev/null

echo ""
echo "🔍 Debug completed. Check the output above to identify the issue."