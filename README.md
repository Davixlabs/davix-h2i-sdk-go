# Davix H2I Go SDK

Official client for the [Davix H2I](https://h2i.davixlabs.io) API: images, PDFs, documents, data and AI tools.
Every method, field list, enum and error code is generated from the same API contract as the server.

## Install

Go 1.21 or newer, standard library only.

```bash
go get github.com/Davixlabs/davix-h2i-sdk-go
```

From version 2 on, the module path ends in the major version (`…/davix-h2i-sdk-go/v2`).

## Use

```go
import h2i "github.com/Davixlabs/davix-h2i-sdk-go"

client, err := h2i.New(os.Getenv("DAVIX_H2I_API_KEY"))
if err != nil {
	log.Fatal(err)
}
result, err := client.Images().Resize(ctx, h2i.Params{"images": "photo.jpg", "width": 800})
var failure *h2i.Error
if errors.As(err, &failure) {
	log.Fatal(failure.Code, failure.Hint, failure.RequestID)
}
err = client.DownloadTo(ctx, result.Files()[0]["url"].(string), "photo-800.jpg")
```

## What it does for you

* **Key safety:** the API key is only sent as a header, is never printed, and never follows a redirect or goes to a download address.
* **Retries:** only failures that are safe to repeat; one Idempotency-Key per call, reused by its retries, so a retry never bills twice.
* **Errors:** every error carries the API's code, status, hint, details and request id.
* **Files:** a plain text value is read from disk only for a field the API defines as a file.
* **New endpoints:** the generic request method reaches public `/v1/` paths this version does not know yet.
* **Metadata:** each endpoint's schema (types, limits, defaults, allowed values) with an optional check before sending.

## Help

[Developer guide](https://h2i.davixlabs.io/developers/) · h2i-support@davixlabs.io
