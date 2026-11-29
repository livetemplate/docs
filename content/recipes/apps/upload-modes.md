---
title: "Upload Modes"
description: "One lvt-upload input, four destinations — Volume, Direct, Proxied, and Preview — chosen entirely by server config."
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/recipes/apps/upload-modes.md"
---

# Upload Modes

Send one file input to four places, picked by server config: the server's disk, cloud storage, a stream through the server, or nowhere. The full source is [`examples/upload-modes/`](https://github.com/livetemplate/docs/tree/main/examples/upload-modes).

## The four modes

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    pick["User picks a file"] e1@--> input["input lvt-upload"]
    input e2@--> volume["Volume: server disk"]
    input e3@--> direct["Direct: cloud storage"]
    input e4@--> proxied["Proxied: your handler"]
    input e5@--> preview["Preview: stays on device"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class pick you
    class volume,direct,proxied,preview seen
```

`UploadConfig.Mode` picks the destination. Leave it out and you get Volume. The [upload reference](/reference/uploads#upload-modes) has the rules for each.

## Declaring each mode

```go include="/examples/upload-modes/main.go" lines="113-137"
```

```html
<input type="file" lvt-upload="volume"  accept="image/*" />
<input type="file" lvt-upload="direct"  accept="image/*" />
<input type="file" lvt-upload="proxied" accept="image/*" />
<input type="file" lvt-upload="preview" accept="image/*" />
```

Four `WithUpload` calls, four identical inputs. `AutoUpload: true` starts each upload when the user picks a file. Every mode reports its result through `ctx.GetCompletedUploads(name)`.

## Volume

Bytes land on the server's disk. With `Dir` set, the file stays there and the app owns the path in `entry.TempPath`. [Avatar Upload](/recipes/apps/avatar-upload) uses this mode.

## Direct

An `External` presigner hands the browser a presigned URL, and the browser PUTs the bytes straight to S3, GCS or similar. The server never sees them. The stored reference comes back in `entry.ExternalRef`. The example's presigner points at its own `/sink` route, so it runs without a cloud account.

## Proxied

```go include="/examples/upload-modes/main.go" lines="46-66"
```

```html include="/examples/upload-modes/upload-modes.tmpl" lines="36-39"
```

The controller implements `UploadStreamer`, and `OnUpload` streams the bytes on to storage with nothing staged on local disk. `part.SetResult` records the reference, which comes back as `entry.ExternalRef`. The `record_id` field reaches `OnUpload` mid-stream because it carries [`lvt-upload-with`](/reference/uploads#sending-form-fields-with-an-upload) and comes before the file input. Of the four modes, only Proxied [delivers a marked field every time](/reference/uploads#marked-fields-are-multipart-only).

## Preview

```html
<input type="file" lvt-upload="preview" accept="image/*" />
{{.lvt.UploadPreview "preview"}}
```

The file stays in the browser, and only its name, type and size reach the server. The client fills the placeholder from `URL.createObjectURL`. The server's entry has `entry.Preview == true` and no `TempPath` or `ExternalRef`.

<details class="more">
<summary>Uploads without a WebSocket</summary>

Every mode completes over plain HTTP when the socket is down, with no change to the controller. Volume falls back to one multipart POST that the server writes to `Dir`. Direct presigns over HTTP, the browser PUTs, and the client sends the entry metadata in an HTTP completion request, so `upload_<field>_complete` still runs. Proxied and Preview make single requests and don't use the socket.

</details>

## Next steps

- [File Upload](/recipes/ui-patterns/forms/file-upload) — a plain multipart form, and a chunked one with live progress.
- [S3 and external uploads](/reference/uploads#s3--external-uploads) — a real presigner for Direct.

## Appendix

### Run it

```bash
cd examples/upload-modes
GOWORK=off ./run.sh
```

Open <http://localhost:8087> and upload into each of the four cards.
