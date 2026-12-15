# shortlink

A small URL shortener written in Go, with click counts and a JSON API. It uses only Go's standard library, so there's nothing to install beyond Go itself.

![Shortening a link, following it and reading its click count with curl](docs/demo.png)

I built it to learn how a real web service fits together in Go: routing, JSON in and out, safe file storage, locking for many requests at once, and testing it all without a running server.

## Run it

Needs Go 1.22 or newer.

```bash
git clone https://github.com/Manjil100/shortlink.git
cd shortlink
go run . -addr :8080
```

Links are saved to `data/links.json`. Use `-data` to keep them somewhere else, and `-base https://your.domain` so the short URLs it hands back use your own address.

## The API

| Method and path | What it does |
| --- | --- |
| `POST /api/links` | Shortens a URL. Send `{"url": "https://..."}`, and add `"code": "my-name"` for a custom code |
| `GET /{code}` | Redirects to the original URL and counts the click |
| `GET /api/links` | Lists every link, most clicked first |
| `GET /api/links/{code}` | Shows one link with its clicks and last click time |
| `DELETE /api/links/{code}` | Deletes a link |
| `GET /health` | Returns `{"status": "ok"}` |

```bash
curl -s localhost:8080/api/links -d '{"url": "https://github.com/Manjil100", "code": "manjil"}'
curl -sI localhost:8080/manjil          # 302 Found, Location: https://github.com/Manjil100
curl -s localhost:8080/api/links/manjil # clicks, created and last_click
```

## Details that matter

- **Readable codes:** random codes are 6 characters long and leave out characters that look alike, such as `0` and `O` or `1` and `l`.
- **No duplicates:** shortening the same URL twice gives back the same link.
- **Safe input:** only `http` and `https` URLs are accepted, request bodies are capped at 4 KB, and custom codes are limited to letters, numbers, `-` and `_`.
- **Safe saving:** each change is written to a temporary file and then renamed into place, so a crash can't leave a broken file.
- **Many users at once:** a mutex guards the links, and the tests run with Go's race detector.
- **Clear errors:** every error comes back as JSON with a plain message and the right status code (400, 404 or 409).

## How it works

| File | Job |
| --- | --- |
| `store.go` | Keeps the links, creates codes and saves to JSON |
| `server.go` | The HTTP routes, using Go 1.22's method and path patterns |
| `main.go` | Flags and starting the server |

## Tests

```bash
go test -race ./...
```

The API tests use `httptest`, so they run a real server in memory. GitHub Actions runs them on Go 1.22 and the latest Go on every push.

## License

MIT
