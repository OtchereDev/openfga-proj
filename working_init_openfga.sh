#!/bin/bash

# Working OpenFGA Healthcare System Initialization Script
# Fixed JSON format for OpenFGA API

set -e

OPENFGA_API_URL="http://localhost:8080"

echo "🚀 Starting OpenFGA Healthcare System initialization..."

# Wait for OpenFGA to be ready
echo "⏳ Waiting for OpenFGA to be ready..."
while ! curl -f $OPENFGA_API_URL/healthz &>/dev/null; do
  echo "   Still waiting for OpenFGA..."
  sleep 2
done
echo "✅ OpenFGA is ready!"

# Create store
echo "📦 Creating OpenFGA store..."
STORE_RESPONSE=$(curl -s -X POST $OPENFGA_API_URL/stores \
  -H "Content-Type: application/json" \
  -d '{
    "name": "healthcare-system-working"
  }')

STORE_ID=$(echo $STORE_RESPONSE | jq -r '.id')
echo "✅ Store created with ID: $STORE_ID"

# Create authorization model with CORRECT format
echo "📋 Creating authorization model..."
AUTH_MODEL='{
  "schema_version": "1.1",
  "type_definitions": [
    {
      "type": "user"
    },
    {
      "type": "role",
      "relations": {
        "member": {
          "this": {}
        }
      },
      "metadata": {
        "relations": {
          "member": {
            "directly_related_user_types": [
              {
                "type": "user"
              }
            ]
          }
        }
      }
    },
    {
      "type": "permission",
      "relations": {
        "can_access": {
          "this": {}
        }
      },
      "metadata": {
        "relations": {
          "can_access": {
            "directly_related_user_types": [
              {
                "type": "user"
              }
            ]
          }
        }
      }
    },
    {
      "type": "report",
      "relations": {
        "owner": {
          "this": {}
        },
        "viewer": {
          "this": {}
        },
        "editor": {
          "this": {}
        },
        "verifier": {
          "this": {}
        }
      },
      "metadata": {
        "relations": {
          "owner": {
            "directly_related_user_types": [
              {
                "type": "user"
              }
            ]
          },
          "viewer": {
            "directly_related_user_types": [
              {
                "type": "user"
              }
            ]
          },
          "editor": {
            "directly_related_user_types": [
              {
                "type": "user"
              }
            ]
          },
          "verifier": {
            "directly_related_user_types": [
              {
                "type": "user"
              }
            ]
          }
        }
      }
    },
    {
      "type": "appointment",
      "relations": {
        "creator": {
          "this": {}
        },
        "viewer": {
          "this": {}
        },
        "editor": {
          "this": {}
        }
      },
      "metadata": {
        "relations": {
          "creator": {
            "directly_related_user_types": [
              {
                "type": "user"
              }
            ]
          },
          "viewer": {
            "directly_related_user_types": [
              {
                "type": "user"
              }
            ]
          },
          "editor": {
            "directly_related_user_types": [
              {
                "type": "user"
              }
            ]
          }
        }
      }
    }
  ]
}'

MODEL_RESPONSE=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/authorization-models \
  -H "Content-Type: application/json" \
  -d "$AUTH_MODEL")

MODEL_ID=$(echo $MODEL_RESPONSE | jq -r '.authorization_model_id')
echo "✅ Authorization model created with ID: $MODEL_ID"

# Save configuration
cat > openfga_config.json << EOF
{
  "store_id": "$STORE_ID",
  "model_id": "$MODEL_ID",
  "api_url": "$OPENFGA_API_URL"
}
EOF

echo "📁 Configuration saved to openfga_config.json"

# Test with CORRECT JSON format
echo "🧪 Testing the configuration..."

# Write tuple
WRITE_RESPONSE=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/write \
  -H "Content-Type: application/json" \
  -d '{
    "writes": {
      "tuple_keys": [
        {
          "user": "user:test-radiologist",
          "relation": "can_access",
          "object": "permission:view_reports"
        }
      ]
    }
  }')

echo "Write response: $WRITE_RESPONSE"

# Check if write was successful
# if echo $WRITE_RESPONSE | jq -e 'has("writes")' > /dev/null 2>&1; then
#     echo "✅ Write operation successful"
# else
#     echo "❌ Write operation failed"
#     echo "Response: $WRITE_RESPONSE"
#     exit 1
# fi

# Test permission check
TEST_RESPONSE=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/check \
  -H "Content-Type: application/json" \
  -d '{
    "tuple_key": {
      "user": "user:test-radiologist",
      "relation": "can_access", 
      "object": "permission:view_reports"
    }
  }')

ALLOWED=$(echo $TEST_RESPONSE | jq -r '.allowed')

if [ "$ALLOWED" = "true" ]; then
  echo "✅ Permission check test passed!"
else
  echo "❌ Permission check test failed!"
  echo "Response: $TEST_RESPONSE"
  exit 1
fi

# Test role membership
curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/write \
  -H "Content-Type: application/json" \
  -d '{
    "writes": {
      "tuple_keys": [
        {
          "user": "user:test-radiologist",
          "relation": "member",
          "object": "role:radiologist"
        }
      ]
    }
  }' > /dev/null

ROLE_TEST=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/check \
  -H "Content-Type: application/json" \
  -d '{
    "tuple_key": {
      "user": "user:test-radiologist",
      "relation": "member", 
      "object": "role:radiologist"
    }
  }')

ROLE_ALLOWED=$(echo $ROLE_TEST | jq -r '.allowed')

if [ "$ROLE_ALLOWED" = "true" ]; then
  echo "✅ Role membership test passed!"
else
  echo "❌ Role membership test failed!"
  echo "Response: $ROLE_TEST"
  exit 1
fi

# Test resource permissions
curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/write \
  -H "Content-Type: application/json" \
  -d '{
    "writes": {
      "tuple_keys": [
        {
          "user": "user:test-radiologist",
          "relation": "owner",
          "object": "report:123"
        }
      ]
    }
  }' > /dev/null

RESOURCE_TEST=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/check \
  -H "Content-Type: application/json" \
  -d '{
    "tuple_key": {
      "user": "user:test-radiologist",
      "relation": "owner", 
      "object": "report:123"
    }
  }')

RESOURCE_ALLOWED=$(echo $RESOURCE_TEST | jq -r '.allowed')

if [ "$RESOURCE_ALLOWED" = "true" ]; then
  echo "✅ Resource permission test passed!"
else
  echo "❌ Resource permission test failed!"
  echo "Response: $RESOURCE_TEST"
  exit 1
fi

# Test cross-role permission (the key feature you wanted)
echo "🎯 Testing cross-role permission assignment..."

# Radiologist gets cashier permission
curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/write \
  -H "Content-Type: application/json" \
  -d '{
    "writes": {
      "tuple_keys": [
        {
          "user": "user:test-radiologist",
          "relation": "can_access",
          "object": "permission:process_payments"
        }
      ]
    }
  }' > /dev/null

CROSS_ROLE_TEST=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/check \
  -H "Content-Type: application/json" \
  -d '{
    "tuple_key": {
      "user": "user:test-radiologist",
      "relation": "can_access", 
      "object": "permission:process_payments"
    }
  }')

CROSS_ROLE_ALLOWED=$(echo $CROSS_ROLE_TEST | jq -r '.allowed')

if [ "$CROSS_ROLE_ALLOWED" = "true" ]; then
  echo "✅ Cross-role permission test passed! Radiologist can now process payments."
else
  echo "❌ Cross-role permission test failed!"
  echo "Response: $CROSS_ROLE_TEST"
  exit 1
fi

# Test permission revocation
echo "🔒 Testing permission revocation..."

# Remove the process_payments permission
curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/write \
  -H "Content-Type: application/json" \
  -d '{
    "deletes": {
      "tuple_keys": [
        {
          "user": "user:test-radiologist",
          "relation": "can_access",
          "object": "permission:process_payments"
        }
      ]
    }
  }' > /dev/null

REVOKE_TEST=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/check \
  -H "Content-Type: application/json" \
  -d '{
    "tuple_key": {
      "user": "user:test-radiologist",
      "relation": "can_access", 
      "object": "permission:process_payments"
    }
  }')

REVOKE_ALLOWED=$(echo $REVOKE_TEST | jq -r '.allowed')

if [ "$REVOKE_ALLOWED" = "false" ]; then
  echo "✅ Permission revocation test passed! Payment permission removed."
else
  echo "❌ Permission revocation test failed!"
  echo "Response: $REVOKE_TEST"
  exit 1
fi

# Clean up test data
curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/write \
  -H "Content-Type: application/json" \
  -d '{
    "deletes": {
      "tuple_keys": [
        {
          "user": "user:test-radiologist",
          "relation": "can_access",
          "object": "permission:view_reports"
        },
        {
          "user": "user:test-radiologist",
          "relation": "member",
          "object": "role:radiologist"
        },
        {
          "user": "user:test-radiologist",
          "relation": "owner",
          "object": "report:123"
        }
      ]
    }
  }' > /dev/null

echo ""
echo "🎉 OpenFGA Healthcare System setup completed successfully!"
echo ""
echo "📋 Configuration Summary:"
echo "   Store ID: $STORE_ID"
echo "   Model ID: $MODEL_ID"
echo "   API URL: $OPENFGA_API_URL"
echo "   Playground: http://localhost:3000"
echo "   pgAdmin: http://localhost:5050"
echo ""
echo "💡 Update your .env file:"
echo "   OPENFGA_STORE_ID=$STORE_ID"
echo "   OPENFGA_MODEL_ID=$MODEL_ID"
echo "   OPENFGA_API_URL=$OPENFGA_API_URL"
echo ""
echo "✅ Verified capabilities:"
echo "   ✓ Basic permission assignment"
echo "   ✓ Role membership"
echo "   ✓ Resource-specific permissions"
echo "   ✓ Cross-role permission assignment"
echo "   ✓ Permission revocation"
echo ""
echo "🚀 Your healthcare authorization system is ready!"
echo "   Next: Update your Go app with the store/model IDs and test the integration."
