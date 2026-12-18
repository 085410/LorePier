CREATE TABLE lorehelm_provisionings (
    chat_tenant_id TEXT PRIMARY KEY NOT NULL,
    operation_id TEXT NOT NULL,
    workspace_id INTEGER NOT NULL,
    owner_id TEXT NOT NULL,
    key_id INTEGER NOT NULL,
    asset_id TEXT NOT NULL,
    encrypted_asset_token TEXT NOT NULL
);
