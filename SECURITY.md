# Security policy

The current Community Edition preview is **v0.1.0-beta.1**. Use it for
community evaluation and testing with non-sensitive data. Use an isolated
environment, keep the default loopback bindings and generate fresh credentials
with the installer. Do not treat this Beta as a certified deployment.

[Report a vulnerability privately](https://github.com/085410/LorePier/security/advisories/new).
Include the release, configuration, impact and a minimal reproduction.
Remove tokens, private documents and personal data before sharing.

## Dependency maintenance

Dependabot alerts and security update proposals are enabled. Maintainers review
changes for compatibility before merging. Source releases and prebuilt image
distribution are reviewed separately.

### Outbound MCP clients

[GO-2026-6911](https://pkg.go.dev/vuln/GO-2026-6911) affects `mcp-go`
before `v1.5.1-0.20261109144041-2f5b9637ea84`. The Beta uses `v1.1.1`.
The affected default HTTP clients can forward credentials and request bodies
across origins on redirects. An SSE server can also supply an endpoint with
a different scheme. This concerns outbound clients talking to an untrusted
or compromised server, including an OAuth authorization server.

LorePier supplies its own HTTP clients to Streamable HTTP, SSE and OAuth.
They validate outbound destinations and deny cross-origin redirects. The
SSE transport separately checks the scheme, host and port of endpoint requests.
OAuth discovery can use a separate authorization server. Configure only
trusted services and issuers, restrict egress and scope tokens to each service.
Publishing a knowledge endpoint for LoreHelm uses the inbound server path.

These application safeguards do not patch the dependency for other consumers.
An SDK update remains subject to OAuth refresh, multi-instance callback and
protocol negotiation tests.

## Optional local model services

LorePier connects to a configured Ollama endpoint through its Go client. The
default Compose stack does not run an Ollama server. Keep any server you add on
a trusted network and use that server's current security guidance before
exposing model-management endpoints. The source audit distinguishes the client
packages linked by LorePier from advisories that affect Ollama server handlers.
