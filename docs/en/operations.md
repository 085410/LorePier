# Workspace operations and deployment

[简体中文](../zh-CN/operations.md)

## Workspace access

Workspace administrators manage members, roles and workspace settings. Give
each published MCP endpoint its own tool and knowledge-base scope. Use a
separate credential with the platform provisioning capability for provisioning.

## Models and provider compatibility

In Settings, add chat, embedding and rerank models. Select an embedding model
before indexing and use the connection check to verify the provider. If you
change the embedding model or dimension for an existing library, rebuild its
index. Choose a configured rerank model in the relevant retrieval settings.

Use the provider's protocol, authentication fields and base URL. Keep provider
credentials in the deployment settings.

## Knowledge graph and messaging

For configurations that use a graph database, deploy the Neo4j service and
enable the graph settings for the workspace. Ordinary hybrid retrieval can be
configured independently.

For supported messaging integrations, configure the channel, reachable service
address and knowledge scope. Verify access and links with a test channel.

## Migrations and sandboxes

Back up the database and persistent files before an upgrade. Start the target
release and confirm health before serving traffic. Keep the previous image and
matching data backup for rollback. See [backup and restore](backup.md).

When a workspace uses a sandbox, choose the deployment backend and verify
execution and uploads with a test workspace. Default Docker deployment keeps
access to the host Docker socket disabled.
