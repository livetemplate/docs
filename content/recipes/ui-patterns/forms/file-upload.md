---
title: "File Upload"
description: "Standard multipart upload and chunked upload with live progress."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/forms/file-upload.tmpl"
---

# File Upload

One handler takes a file two ways: a plain multipart form, or a chunked upload with a live progress bar.

```embed-lvt path="/apps/ui-patterns/forms/file-upload" upstream="http://localhost:9091" height="380px"
```

## Template

```html include="/examples/patterns/templates/forms/file-upload.tmpl"
```

The first form is a standard `multipart/form-data` form and works without JavaScript. The second adds `lvt-upload="chunked-doc"`, which sends the file in chunks over the WebSocket, and `{{range .lvt.Uploads "chunked-doc"}}` renders each file's progress.

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="file-upload"
```

```go include="/examples/patterns/state_forms.go" region="file-upload-state"
```

`WithUpload` declares each field and its size caps. `chunked-doc` uses 1 KB chunks so the progress bar moves on small files. `Upload` reads the completed entries and flashes the file name.

<details class="more">
<summary>Where the bytes go</summary>

Neither field sets `Mode`, so both use the default, Volume: the bytes land on the server's disk, and the handler reads them from `entry.TempPath`. The [other upload modes](/reference/uploads#upload-modes) send the bytes elsewhere.

</details>

## When to use

- Any file input.

## Next steps

- [Upload Modes](/recipes/apps/upload-modes): one input, four destinations for the bytes.
- [Uploads](/reference/uploads): the full upload reference.
