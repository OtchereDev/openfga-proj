#!/bin/bash

# OpenFGA Healthcare System Initialization Script - Current SDK Version
# This script sets up OpenFGA with the correct authorization model for the updated implementation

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
    "name": "healthcare-system-v2"
  }')

STORE_ID=$(echo $STORE_RESPONSE | jq -r '.id')
echo "✅ Store created with ID: $STORE_ID"

# Create authorization model - Updated for current implementation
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
              },
              {
                "type": "role",
                "relation": "member"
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
          "union": {
            "child": [
              {
                "this": {}
              },
              {
                "computed_userset": {
                  "object": "",
                  "relation": "owner"
                }
              }
            ]
          }
        },
        "editor": {
          "union": {
            "child": [
              {
                "this": {}
              },
              {
                "computed_userset": {
                  "object": "",
                  "relation": "owner"
                }
              }
            ]
          }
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
              },
              {
                "type": "role",
                "relation": "member"
              }
            ]
          },
          "editor": {
            "directly_related_user_types": [
              {
                "type": "user"
              },
              {
                "type": "role",
                "relation": "member"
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
          "union": {
            "child": [
              {
                "this": {}
              },
              {
                "computed_userset": {
                  "object": "",
                  "relation": "creator"
                }
              }
            ]
          }
        },
        "editor": {
          "union": {
            "child": [
              {
                "this": {}
              },
              {
                "computed_userset": {
                  "object": "",
                  "relation": "creator"
                }
              }
            ]
          }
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
              },
              {
                "type": "role",
                "relation": "member"
              }
            ]
          },
          "editor": {
            "directly_related_user_types": [
              {
                "type": "user"
              },
              {
                "type": "role",
                "relation": "member"
              }
            ]
          }
        }
      }
    },
    {
      "type": "financial_record",
      "relations": {
        "viewer": {
          "this": {}
        },
        "editor": {
          "this": {}
        }
      },
      "metadata": {
        "relations": {
          "viewer": {
            "directly_related_user_types": [
              {
                "type": "user"
              },
              {
                "type": "role",
                "relation": "member"
              }
            ]
          },
          "editor": {
            "directly_related_user_types": [
              {
                "type": "user"
              },
              {
                "type": "role",
                "relation": "member"
              }
            ]
          }
        }
      }
    },
    {
      "type": "department",
      "relations": {
        "manager": {
          "this": {}
        },
        "member": {
          "this": {}
        },
        "parent": {
          "this": {}
        }
      },
      "metadata": {
        "relations": {
          "manager": {
            "directly_related_user_types": [
              {
                "type": "user"
              }
            ]
          },
          "member": {
            "directly_related_user_types": [
              {
                "type": "user"
              }
            ]
          },
          "parent": {
            "directly_related_user_types": [
              {
                "type": "department"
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

# Setup default roles (updated for new permission structure)
echo "👥 Setting up healthcare roles..."

# Create role memberships - these are now just markers
ROLES=("frontdesk" "cashier" "radiographer" "reportingassistant" "radiologist" "accountant" "admin")

# We'll create a test setup to demonstrate the pattern
echo "🔐 Setting up sample permissions for demonstration..."

# Create a sample radiologist user with permissions
curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/write \
  -H "Content-Type: application/json" \
  -d '{
    "writes": [
      {"user": "role:radiologist", "relation": "member", "object": "role:radiologist"},
      {"user": "role:frontdesk", "relation": "member", "object": "role:frontdesk"},
      {"user": "role:cashier", "relation": "member", "object": "role:cashier"},
      {"user": "role:admin", "relation": "member", "object": "role:admin"}
    ]
  }' > /dev/null

echo "✅ Base roles created!"

# Test the setup with a sample user
echo "🧪 Testing the configuration..."

# Create a test user with radiologist permissions
curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/write \
  -H "Content-Type: application/json" \
  -d '{
    "writes": [
      {"user": "user:test-radiologist", "relation": "member", "object": "role:radiologist"},
      {"user": "user:test-radiologist", "relation": "can_access", "object": "permission:view_reports"},
      {"user": "user:test-radiologist", "relation": "can_access", "object": "permission:create_reports"},
      {"user": "user:test-radiologist", "relation": "can_access", "object": "permission:verify_reports"}
    ]
  }' > /dev/null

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
  echo "✅ Test passed! Radiologist can view reports"
else
  echo "❌ Test failed! Check configuration"
  echo "Response: $TEST_RESPONSE"
  exit 1
fi

# Test cross-role permission assignment
curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/write \
  -H "Content-Type: application/json" \
  -d '{
    "writes": [
      {"user": "user:test-radiologist", "relation": "can_access", "object": "permission:process_payments"}
    ]
  }' > /dev/null

# Test the additional permission
CROSS_ROLE_TEST=$(curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/check \
  -H "Content-Type: application/json" \
  -d '{
    "tuple_key": {
      "user": "user:test-radiologist",
      "relation": "can_access", 
      "object": "permission:process_payments"
    }
  }')

CROSS_ALLOWED=$(echo $CROSS_ROLE_TEST | jq -r '.allowed')

if [ "$CROSS_ALLOWED" = "true" ]; then
  echo "✅ Cross-role permission test passed!"
else
  echo "❌ Cross-role permission test failed!"
  exit 1
fi

# Clean up test data
curl -s -X POST $OPENFGA_API_URL/stores/$STORE_ID/write \
  -H "Content-Type: application/json" \
  -d '{
    "deletes": [
      {"user": "user:test-radiologist", "relation": "member", "object": "role:radiologist"},
      {"user": "user:test-radiologist", "relation": "can_access", "object": "permission:view_reports"},
      {"user": "user:test-radiologist", "relation": "can_access", "object": "permission:create_reports"},
      {"user": "user:test-radiologist", "relation": "can_access", "object": "permission:verify_reports"},
      {"user": "user:test-radiologist", "relation": "can_access", "object": "permission:process_payments"}
    ]
  }' > /dev/null

echo ""
echo "🎉 OpenFGA Healthcare System setup completed successfully!"
echo ""
echo "📋 Configuration Summary:"
echo "   Store ID: $STORE_ID"
echo "   Model ID: $MODEL_ID"
echo "   API URL: $OPENFGA_API_URL"
echo "   Playground: http://localhost:3000"
echo ""
echo "💡 Next steps:"
echo "   1. Update your .env file with the store and model IDs:"
echo "      OPENFGA_STORE_ID=$STORE_ID"
echo "      OPENFGA_MODEL_ID=$MODEL_ID"
echo "   2. Start your Go application"
echo "   3. Test with the provided test script: ./test_openfga.sh"
echo "   4. Visit the playground to visualize relationships"
echo ""
echo "🔗 Quick test commands:"
echo "   # Check the test script:"
echo "   chmod +x test_openfga.sh && ./test_openfga.sh"
echo ""
echo "   # Manual permission check:"
echo "   curl -X POST $OPENFGA_API_URL/stores/$STORE_ID/check \\"
echo "     -H 'Content-Type: application/json' \\"
echo "     -d '{\"tuple_key\":{\"user\":\"user:123\",\"relation\":\"can_access\",\"object\":\"permission:view_reports\"}}'"
echo ""
echo "🚀 Your healthcare authorization system is ready!"