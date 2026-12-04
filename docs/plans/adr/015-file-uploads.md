# ADR-015: File uploads (staged)

- **Status:** Accepted (planning). Scheduled in milestone M6.
- **Related:** ADR-004, ADR-008, `subsystems/forms.md`

## Context

Filament's FileUpload field (FilePond) uploads each file as soon as it is chosen, to a temporary Livewire upload. The file is moved to its final disk only when the form saves. The user therefore sees progress and previews, and validation errors on other fields do not force a re-upload (research/filament.md §6).

Laravel for Go facts (research/laravel-go.md Part B §9):

- Uploaded request files are deleted after the response, so `upload.Store(r, disk, dir)` must be called inside the handler.
- There is no temporary-upload staging and no orphan cleanup.
- Disks provide `Move`, `Delete` and `TemporaryURL`. Direct-to-S3 `storage.TemporaryUploadURL` exists, but local-disk support is UNVERIFIED.
- The request size limits are 2 MiB and 16 MiB (https://laravel.com/go/docs/routing).

## Options

### A. A staged upload endpoint, with the form submitting tokens (chosen)

### B. Send files with the form submit (multipart)

Inertia switches to `FormData` automatically.

- **For:** simple, with no extra endpoint.
- **Against:**
  - Every validation failure means the browser re-sends the files, or the user re-selects them because file inputs cannot be refilled.
  - The request size limit applies to the whole form.
  - There is no per-file progress or preview before saving.

### C. Direct-to-cloud uploads only (presigned URLs)

- **Against:** not available on local disks (UNVERIFIED), and it needs CORS on the bucket.

## Decision

**A, with direct-to-S3 as an opt-in variant** (`.Direct()`, after v1).

1. Choosing a file in the field calls `POST /{panel}/-/uploads` (multipart) with the field ID and page signature. The server validates the file against the field's rules (ADR-008: `File`, `Image`, `Mimes`, `Max`), stores it with `upload.Store(r, disk, "tungsten-tmp/<userID>")`, and returns `{token, name, size, mime, previewUrl}`. The token is an HMAC-signed ID that binds the path, the user and an expiry.
2. The field's state holds tokens for new files and stored paths for existing files. Removing a pending file calls `DELETE /-/uploads/{token}`.
3. On save, the server verifies each token, checks it belongs to the current user and has not expired, and `Move`s the file to the field's final directory on the target disk. It saves the final path into the record, and deletes files that were replaced or removed when `.DeleteReplaced()` is set (the default).
4. A scheduled task removes `tungsten-tmp/*` files older than 24 hours.

- **UI:** a registry `file-upload` component built from shadcn primitives: `Button`, `Progress`, `Card`, and `Item` for the file list. It has a drop zone, per-file progress from Inertia `http` upload progress, image previews and reordering. **No FilePond.** `react-dropzone` is an optional dependency of the registry item, for drag-and-drop handling.
- **Image editing** (crop, resize) is later. It would add `react-easy-crop` in an opt-in registry item, with server-side processing via a Go image library (UNVERIFIED choice).

## Consequences

- The upload experience matches Filament's, and failed validation never loses uploaded files.
- **Cost:** an endpoint, a signed-token scheme, a cleanup task, and per-user temporary storage.
- **Security:** files are validated at upload time and again (by token) at save time, temporary paths are per user, and the final path is generated on the server, never taken from the client name (https://laravel.com/go/docs/filesystem#file-uploads).

## Milestone 6 result (2026-12-03)

Built as decided, with these details:

- **Endpoints.** `POST /{panel}/-/uploads` takes a multipart body: a `request` part, the JSON `UploadRequest` (`{route, pageKey, signature, schema, field, state, mounted}`), and a `file` part. `DELETE /{panel}/-/uploads/{token}` deletes a staged file. Both sit in the panel's throttled live group, behind authentication, the Access gate and the page signature check. The server walks the form with the posted state, so only a visible, enabled `FileUpload` field takes files. The field's own rules (`Image`, `AcceptedTypes`, `MinSize`, `MaxSize`) run at upload time and answer 422.
- **Token.** `base64url(claims) + "." + HMAC-SHA256`, keyed by a key derived from the app key with the label `tungsten.upload-token.v1`. The claims bind the panel and field name, the user's key, the staged path, the client's name, size, MIME type and a 24-hour expiry. A token is refused for another field, user, panel or app key, when tampered with, after expiry, and for a path outside `tungsten-tmp/` (`internal/upload`).
- **Staging.** Files go to `tungsten-tmp/<first 8 bytes of sha256(panel|user) in hex>/<random name>.<ext>` on the panel's staging disk, set with `panel.UploadDisk(name)`. The default is the app's default disk, so staged files are private. The preview URL is a one-hour temporary URL.
- **State.** The field's value is a list of `{token?, path?, name, size?, mime?, url?}`, also for a single file. The column holds a string for a single file and a JSON list for `Multiple()`. On submit, an item is a token or a path, never both, and a `path` item must be a file the record already has, so a forged path can't claim another file (also checked again when the save dehydrates the state). A file upload inside a repeater item or builder block fails the schema check: its files would never leave staging, and its paths can't be checked against the record.
- **Save.** Each token is verified again, and its staged file must still exist. A token works once: the save claims its staged file with an atomic `cache.Add` (for the token's lifetime) before moving it, so two saves can't point two records at one file. A save that rolls back after the claim leaves the file staged but its token used, so the user uploads it again. The file gets its final path in the save's transaction (`Directory(dir)` plus the random staged name, or with `PreserveFilenames()` the client name, cleaned to letters, digits, `-` and `_`, with the extension of the type detected from the file's bytes, never the client's extension), and is moved with `db.AfterCommit`, so a rolled back save leaves the file staged. Replaced and removed files are deleted after commit unless `DeleteReplaced(false)`. The field's default disk is `public`.
- **Pruning.** The package schedules `tungsten:prune-uploads` hourly. It deletes files under `tungsten-tmp/` on every panel's staging disk whose last-modified time is a day before `date.Now` or older.
- **UI.** The registry item `file-upload` uses only `Button` and native drag and drop. It has per-file progress from Inertia's HTTP client, an image preview, open and download links, up and down reorder buttons and remove. No new npm dependency was added, so `react-dropzone` and `Progress`/`Item` are not used (S24 has nothing new to check).
- **U19 holds.** A multipart `POST` with `_method=DELETE` reaches the `DELETE` route (`TestMultipartRequestsCanSpoofTheirMethod`). Form submits stay JSON, because files never travel with them.
