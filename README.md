# Local URL shortener

Turn a long URL into an eight-character code and open it at `http://127.0.0.1:3000/<code>`. The service uses Go's standard library and keeps links in memory.

## Run

From this directory, use Go 1.22 or newer:

```sh
go run .
```

On 64-bit x86 Windows, you can also launch the included build from PowerShell without installing Go:

```powershell
.\shortener.exe
```

Leave the process running while using the links. Press Ctrl+C to stop it. The server listens only on your computer.

## Shorten a URL

Send a JSON object to `POST /api/shorten`. For example, in PowerShell:

```powershell
$base = 'http://127.0.0.1:3000'
$body = @{ url = 'https://example.com/articles/getting-started?lang=en' } | ConvertTo-Json
$result = Invoke-RestMethod -Method Post -Uri "$base/api/shorten" -ContentType 'application/json' -Body $body
Start-Process "$base/$($result.code)"
```

The API returns `{"code":"6exy5ek2"}`. The last command opens the short link in your browser, which follows the redirect to the original URL, including its query string.

## Inspect a redirect

With curl in Bash or another POSIX shell:

```sh
curl -sS http://127.0.0.1:3000/api/shorten \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.org/docs/reference#examples"}'
# {"code":"UHNbLPYG"}

curl -I http://127.0.0.1:3000/UHNbLPYG
# HTTP/1.1 302 Found
# Location: https://example.org/docs/reference#examples
```

## Behavior

- Each code is the URL-safe Base64 encoding of the first six bytes of the URL's SHA-256 digest. Surrounding whitespace is trimmed. Other differences, including a trailing slash, count as different input.
- Missing or blank URLs, malformed JSON, and URLs without an HTTP or HTTPS scheme and hostname receive a `400` response with a JSON error message. Request bodies larger than 16 KiB receive `413`.
- Unknown codes return `404`. If two different URLs produce the same code, the second request returns `409` and the first link keeps working.
- Stopping the server clears its map. Posting the same URL again after a restart restores the same code.
