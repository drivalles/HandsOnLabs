SCRIPT_DIR=$(dirname "$(realpath "$0")")
PARENT_DIR=$(dirname "$SCRIPT_DIR")
cd "$PARENT_DIR" || exit

# RUN MANUALLY to clone the highlevel-api-docs repository if it doesn't exist
# git clone --branch v3.0.0 https://github.com/GoHighLevel/highlevel-api-docs "./api/ghl/highlevel-api-docs"
# git clone --branch v3_spec https://github.com/GoHighLevel/highlevel-api-docs "./api/ghl/highlevel-api-docs"
if [ -d "$PARENT_DIR/api/ghl/highlevel-api-docs" ]; then
  cp "$PARENT_DIR/api/ghl/highlevel-api-docs/common/common-schemas.json" "$PARENT_DIR/api/ghl/updated/common/common-schemas.json"
  cp "$PARENT_DIR/api/ghl/highlevel-api-docs/apps/contacts.json" "$PARENT_DIR/api/ghl/updated/apps/contacts.json"
  cp "$PARENT_DIR/api/ghl/highlevel-api-docs/apps/oauth.json" "$PARENT_DIR/api/ghl/updated/apps/oauth.json"
  cp "$PARENT_DIR/api/ghl/highlevel-api-docs/apps/opportunities.json" "$PARENT_DIR/api/ghl/updated/apps/opportunities.json"
  cp "$PARENT_DIR/api/ghl/highlevel-api-docs/apps/conversations.json" "$PARENT_DIR/api/ghl/updated/apps/conversations.json"
  cp "$PARENT_DIR/api/ghl/highlevel-api-docs/apps/users.json" "$PARENT_DIR/api/ghl/updated/apps/users.json"
fi

echo "generating go client code from OpenAPI specifications."
oapi-codegen --config=$PARENT_DIR/api/ghl/common-cfg.yaml "$PARENT_DIR/api/ghl/updated/common/common-schemas.json"
oapi-codegen --config=$PARENT_DIR/api/ghl/oauth-cfg.yaml "$PARENT_DIR/api/ghl/updated/apps/oauth.json"
oapi-codegen --config=$PARENT_DIR/api/ghl/contacts-cfg.yaml "$PARENT_DIR/api/ghl/updated/apps/contacts.json"
oapi-codegen --config=$PARENT_DIR/api/ghl/opportunities-cfg.yaml "$PARENT_DIR/api/ghl/updated/apps/opportunities.json"
oapi-codegen --config=$PARENT_DIR/api/ghl/conversations-cfg.yaml "$PARENT_DIR/api/ghl/updated/apps/conversations.json"
oapi-codegen --config=$PARENT_DIR/api/ghl/users-cfg.yaml "$PARENT_DIR/api/ghl/updated/apps/users.json"
oapi-codegen --config=$PARENT_DIR/api/ghl/locations-cfg.yaml "$PARENT_DIR/api/ghl/updated/apps/locations.json"
echo "go client code generation completed successfully."