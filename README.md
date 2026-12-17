# Throttle

Go implementations of fixed-window, sliding-window, and token-bucket rate limiters.

Each limiter exposes `Allow(userID string) bool`. Run tests with:

```sh
go test ./...
```
