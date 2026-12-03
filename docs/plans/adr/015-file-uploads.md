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
