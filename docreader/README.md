# LorePier document parser

The parser accepts documents through the internal gRPC service defined in [docreader.proto](proto/docreader.proto). The server extracts text and returns source locations when the selected parser can provide them.

In an isolated source test, Markdown and DOCX each returned the expected text through gRPC. The service rejected requests with a missing or invalid authentication token. Source locations, other formats, and image distribution are still under review.

The [Dockerfile](Dockerfile) uses the locked Python dependencies and includes the [source notices](../NOTICE). The [parser Compose file](../compose.parser.yaml) defines a source build, health check, and an internal network without host port mappings. Set a dedicated random `GRPC_AUTH_TOKEN` for the authorized backend. Use the service's TLS configuration when traffic crosses trust boundaries. The complete knowledge platform has a separate deployment milestone.
