CREATE TABLE lorehelm_provisionings (
    chat_tenant_id VARCHAR(128) PRIMARY KEY,
    operation_id VARCHAR(36) NOT NULL,
    workspace_id BIGINT NOT NULL,
    owner_id VARCHAR(36) NOT NULL,
    key_id BIGINT NOT NULL,
    asset_id VARCHAR(36) NOT NULL,
    encrypted_asset_token TEXT NOT NULL
);
