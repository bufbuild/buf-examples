![The Buf logo](https://raw.githubusercontent.com/bufbuild/buf-examples/main/.github/buf-logo.svg)

# Buf Schema Registry webhook receiver example

The Buf Schema Registry (BSR) uses webhooks to notify your backend services of events, such as commits pushed to a module.
This directory contains example code for [receiving webhook events with Connect][docs].

The receiver in [`cmd/main.go`](cmd/main.go) implements the `HandleEvent` RPC of `buf.registry.webhook.v1.EventService`.
It prints pings and pushed commits, and acknowledges every other event type.
It doesn't verify signatures or deduplicate events.

Run it with `go run ./cmd`.
It listens on `localhost:8080`.

[docs]: https://buf.build/docs/bsr/admin/instance/webhooks/#write-a-receiver
