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

The first form is a standard `multipart/form-data` form, so it [works without JavaScript](/recipes/progressive-enhancement/). The second adds `lvt-upload="chunked-doc"`, which sends the file in chunks over the WebSocket, and `{{range .lvt.Uploads "chunked-doc"}}` renders each file's progress.

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="file-upload"
```

```go include="/examples/patterns/state_forms.go" region="file-upload-state"
```

`WithUpload` declares each field and its size caps. `chunked-doc` uses 1 KB chunks so the progress bar moves on small files. `Upload` reads the completed entries and flashes the file name.

Neither field sets `Mode`, so the bytes land on the server's disk, the default of the four [upload modes](/reference/uploads#upload-modes).

## When to use

- A file sent along with a form.
- Large files, where the chunked form shows progress.

## Next steps

- [Upload Modes](/recipes/apps/upload-modes): one input, four destinations for the bytes.
- [Avatar Upload](/recipes/apps/avatar-upload): an upload that ends up on the page.
- [Resetting and keeping form input](/recipes/ui-patterns/forms/form-reset): why both forms carry `lvt-form:preserve`.
