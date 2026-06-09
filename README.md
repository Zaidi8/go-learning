# Concurrent Service Health Monitor

A tiny uptime monitor in Go. Register URLs over a REST API and the service checks them on a schedule in the background, keeping each one's latest status in memory.

## The problem it solves

When you depend on several services or endpoints, you want one place that answers a single question: which of these is up right now, and which is down? This service lets you add URLs at runtime, re-checks them all automatically every few seconds, and reports the latest result for each — distinguishing *unreachable* (DNS/connection/timeout failures) from *reachable but unhealthy* (the server answered with an error status).

## Run it locally

Requires Go 1.22+.

```bash
git clone <your-repo-url>
cd <your-repo>
go run .
```

The server listens on `http://localhost:8080`.

```bash
# register a URL to watch
curl -X POST localhost:8080/targets -d '{"url":"https://google.com"}'

# see the latest status of everything
curl localhost:8080/status
# [{"url":"https://google.com","status":200,"err":""}]
```