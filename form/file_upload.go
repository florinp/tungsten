package form

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strings"
	"unicode"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/internal/upload"
	"github.com/florinp/tungsten/internal/validate"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/tenancy"
	"github.com/florinp/tungsten/wire"
)

// imageTypes are the MIME types rule.Image accepts.
var imageTypes = []string{"image/jpeg", "image/png", "image/gif", "image/bmp", "image/webp"}

// FileUploadField uploads files (ADR-015). Each file is sent to the
// panel's uploads endpoint as soon as it is picked, validated there and
// staged, so it survives a failed form submission. Saving the form moves
// the staged files to Directory on Disk and saves their paths: a string
// column for one file, or a list such as db.JSON[[]string] with Multiple.
type FileUploadField struct {
	FieldBase[*FileUploadField]
	disk              string
	directory         string
	multiple          bool
	minFiles          int
	maxFiles          int
	image             bool
	accepted          []string
	minSize           int
	maxSize           int
	reorderable       bool
	downloadable      bool
	openable          bool
	preserveFilenames bool
	deleteReplaced    bool
}

// FileUpload returns a file upload bound to the state path name. Files
// are stored on the "public" disk unless Disk names another.
func FileUpload(name string) *FileUploadField {
	f := &FileUploadField{disk: "public", deleteReplaced: true}
	f.FieldBase = newFieldBase(f, name)
	f.defaultVal = []any{}

	return f
}

// Disk sets the disk the files are saved on.
func (f *FileUploadField) Disk(name string) *FileUploadField {
	f.disk = name

	return f
}

// Directory sets the directory on the disk the files are saved in.
func (f *FileUploadField) Directory(dir string) *FileUploadField {
	f.directory = strings.Trim(dir, "/")

	return f
}

// Multiple accepts several files; the column holds a list of paths.
func (f *FileUploadField) Multiple() *FileUploadField {
	f.multiple = true

	return f
}

// MinFiles requires at least n files.
func (f *FileUploadField) MinFiles(n int) *FileUploadField {
	f.minFiles = n

	return f
}

// MaxFiles allows at most n files.
func (f *FileUploadField) MaxFiles(n int) *FileUploadField {
	f.maxFiles = n

	return f
}

// Image accepts images only, and shows previews.
func (f *FileUploadField) Image() *FileUploadField {
	f.image = true

	return f
}

// AcceptedTypes accepts files of the given MIME types, such as
// "application/pdf" or "image/*", or extensions, such as "csv". The type
// is detected from each file's contents.
func (f *FileUploadField) AcceptedTypes(types ...string) *FileUploadField {
	f.accepted = types

	return f
}

// MaxSize allows files of at most kb kilobytes.
func (f *FileUploadField) MaxSize(kb int) *FileUploadField {
	f.maxSize = kb

	return f
}

// MinSize requires files of at least kb kilobytes.
func (f *FileUploadField) MinSize(kb int) *FileUploadField {
	f.minSize = kb

	return f
}

// Reorderable lets the user change the order of the files.
func (f *FileUploadField) Reorderable() *FileUploadField {
	f.reorderable = true

	return f
}

// Downloadable shows a download link for each saved file.
func (f *FileUploadField) Downloadable() *FileUploadField {
	f.downloadable = true

	return f
}

// Openable shows a link that opens each saved file in a new tab.
func (f *FileUploadField) Openable() *FileUploadField {
	f.openable = true

	return f
}

// PreserveFilenames saves files under the names they were uploaded with,
// rather than random ones. A file with the same name in the directory is
// replaced.
func (f *FileUploadField) PreserveFilenames() *FileUploadField {
	f.preserveFilenames = true

	return f
}

// DeleteReplaced sets whether a saved file that the user removed or
// replaced is deleted from the disk once the form is saved. It is on by
// default.
func (f *FileUploadField) DeleteReplaced(on bool) *FileUploadField {
	f.deleteReplaced = on

	return f
}

// uploadRules are the rules a picked file is checked against.
func (f *FileUploadField) uploadRules() []validation.Rule {
	rules := []validation.Rule{rule.File}
	if f.image {
		rules = append(rules, rule.Image)
	}
	if len(f.accepted) > 0 {
		rules = append(rules, rule.Mimes(f.accepted...))
	}
	if f.minSize > 0 {
		rules = append(rules, rule.Min(f.minSize))
	}
	if f.maxSize > 0 {
		rules = append(rules, rule.Max(f.maxSize))
	}

	return rules
}

// StageUpload validates a picked file and stages it.
func (f *FileUploadField) StageUpload(c schema.Context, _ string, file *web.Upload) (wire.UploadedFile, error) {
	stage, ok := upload.From(c)
	if !ok {
		return wire.UploadedFile{}, errNoStage
	}
	errs, err := validate.Validate(c, []validate.Field{{
		Path:     "file",
		Label:    f.labelText(),
		Required: true,
		Rules:    f.uploadRules(),
		Messages: f.messages,
	}}, map[string]any{"file": upload.File(file)})
	if err != nil {
		return wire.UploadedFile{}, err
	}
	if len(errs) > 0 {
		return wire.UploadedFile{}, &web.InputError{Fields: errs}
	}

	token, claims, err := stage.Store(c, f.name, file)
	if err != nil {
		return wire.UploadedFile{}, err
	}

	return wire.UploadedFile{
		Token: token,
		Name:  claims.Name,
		Size:  claims.Size,
		Mime:  claims.Mime,
		URL:   stage.PreviewURL(c, claims),
	}, nil
}

var errNoStage = errors.New("form: file uploads work only in a panel's forms")

func (f *FileUploadField) typeRules(c schema.Context) []validation.Rule {
	rules := []validation.Rule{rule.List}
	if f.minFiles > 0 {
		rules = append(rules, rule.Min(f.minFiles))
	}
	switch {
	case f.maxFiles > 0:
		rules = append(rules, rule.Max(f.maxFiles))
	case !f.multiple:
		rules = append(rules, rule.Max(1))
	}

	return append(rules, filesRule{f: f, saved: f.savedPaths(c)})
}

// savedPaths returns the paths the record being edited has saved.
func (f *FileUploadField) savedPaths(c schema.Context) []string {
	if c.Record == nil {
		return nil
	}
	raw, err := encodeRecord(c.Record)
	if err != nil {
		return nil
	}

	return pathsOf(raw[f.name])
}

func pathsOf(value any) []string {
	switch v := value.(type) {
	case string:
		if v != "" {
			return []string{v}
		}
	case []any:
		var out []string
		for _, item := range v {
			if s, ok := item.(string); ok && s != "" {
				out = append(out, s)
			}
		}
		return out
	}

	return nil
}

// filesRule checks each file in the state. An item is a staged file or a
// saved one, never both. A staged file's token must be valid for this
// field and user, its file still staged, and its type and size allowed. A
// saved file's path must be one the record already has, so a browser
// cannot point the record at another file.
type filesRule struct {
	f     *FileUploadField
	saved []string
}

func (r filesRule) Validate(ctx context.Context, field validation.Field) error {
	list, _ := field.Value.([]any)
	stage, staged := upload.From(ctx)
	for _, item := range list {
		m, _ := item.(map[string]any)
		token, _ := m["token"].(string)
		saved, _ := m["path"].(string)
		switch {
		case token != "" && saved != "":
			return r.fail(ctx, field)
		case token != "" && staged:
			claims, err := stage.Verify(ctx, r.f.name, token)
			if err != nil || !r.f.allows(claims) || !stage.Available(ctx, claims) {
				return r.fail(ctx, field)
			}
		case saved != "" && slices.Contains(r.saved, saved):
		default:
			return r.fail(ctx, field)
		}
	}

	return nil
}

func (r filesRule) fail(ctx context.Context, field validation.Field) error {
	message, _ := lang.Lookup(ctx, "forms.file-upload.invalid")

	return field.Fail(message)
}

// allows checks a staged file's type and size again, since the token may
// have been made for another field of the same name.
func (f *FileUploadField) allows(c upload.Claims) bool {
	if f.image && !slices.Contains(imageTypes, c.Mime) {
		return false
	}
	if len(f.accepted) > 0 && !slices.ContainsFunc(f.accepted, func(want string) bool { return mimeMatches(want, c) }) {
		return false
	}
	if f.maxSize > 0 && c.Size > int64(f.maxSize)*1024 {
		return false
	}

	return f.minSize == 0 || c.Size >= int64(f.minSize)*1024
}

func mimeMatches(want string, c upload.Claims) bool {
	if family, ok := strings.CutSuffix(want, "/*"); ok {
		got, _, _ := strings.Cut(c.Mime, "/")
		return strings.EqualFold(got, family)
	}
	if strings.Contains(want, "/") {
		return strings.EqualFold(want, c.Mime)
	}
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(c.Path), "."))
	want = strings.ToLower(want)
	if want == "jpeg" {
		want = "jpg"
	}
	if ext == "jpeg" {
		ext = "jpg"
	}

	return ext == want
}

// FormatState shows the saved paths as files.
func (f *FileUploadField) FormatState(c schema.Context, value any) (any, error) {
	paths := pathsOf(value)
	disk := upload.DiskNamed(c, f.disk)
	files := make([]any, len(paths))
	for i, p := range paths {
		files[i] = map[string]any{
			"path": p,
			"name": path.Base(p),
			"url":  upload.URL(c, disk, p),
		}
	}

	return files, nil
}

// DehydrateState saves the paths of the files in the state. Staged files
// get their final paths now, and are moved there once the save commits,
// so a rolled back save leaves them staged. Saved files the user removed
// are deleted once the save commits, unless DeleteReplaced(false).
func (f *FileUploadField) DehydrateState(c schema.Context, value any) (any, error) {
	list, _ := value.([]any)
	disk := upload.DiskNamed(c, f.disk)
	before := f.savedPaths(c)
	var paths []string
	for _, item := range list {
		m, _ := item.(map[string]any)
		token, _ := m["token"].(string)
		saved, _ := m["path"].(string)
		if saved != "" {
			// Validation checked this already; a save that skipped it
			// must not claim another file either.
			if token != "" || !slices.Contains(before, saved) {
				return nil, f.invalid(c)
			}
			paths = append(paths, saved)
			continue
		}
		stage, ok := upload.From(c)
		if !ok {
			return nil, errNoStage
		}
		claims, err := stage.Verify(c, f.name, token)
		if err != nil {
			return nil, f.invalid(c)
		}
		if err := stage.Claim(c, claims); errors.Is(err, upload.ErrInvalid) {
			return nil, f.invalid(c)
		} else if err != nil {
			return nil, err
		}
		final := f.storedName(claims)
		if f.directory != "" {
			final = f.directory + "/" + final
		}
		if t, ok := tenancy.From(c); ok {
			// In a panel with tenancy, each tenant's files have their
			// own directory, named by its primary key, which doesn't
			// change.
			final = "tenants/" + url.PathEscape(fmt.Sprint(t.ID)) + "/" + final
		}
		paths = append(paths, final)
		staging := stage.Disk(c)
		from := claims.Path
		if err := db.AfterCommit(c, func(ctx context.Context) error {
			return staging.MoveToDisk(ctx, from, disk, final)
		}); err != nil {
			return nil, err
		}
	}

	if f.deleteReplaced {
		for _, old := range before {
			if slices.Contains(paths, old) {
				continue
			}
			if err := db.AfterCommit(c, func(ctx context.Context) error {
				return disk.Delete(ctx, old)
			}); err != nil {
				return nil, err
			}
		}
	}

	if f.multiple {
		out := make([]any, len(paths))
		for i, p := range paths {
			out[i] = p
		}
		return out, nil
	}
	if len(paths) == 0 {
		return nil, nil
	}

	return paths[0], nil
}

// invalid is the error of a file the save can't take.
func (f *FileUploadField) invalid(c schema.Context) error {
	var errs validation.Errors
	errs.Add(f.name, lang.T(c, "forms.file-upload.invalid"))

	return &web.InputError{Fields: errs}
}

// storedName is the name a staged file is saved under: its random staged
// name, or with PreserveFilenames the client's name, cleaned, with the
// extension of the type detected from the file's contents. The client's
// extension is never used, so a file can't be saved as, say, page.html.
func (f *FileUploadField) storedName(c upload.Claims) string {
	staged := path.Base(c.Path)
	if !f.preserveFilenames {
		return staged
	}
	ext := path.Ext(staged)
	client := path.Base(strings.ReplaceAll(c.Name, "\\", "/"))
	stem := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			return r
		case r == ' ' || r == '.':
			return '-'
		}
		return -1
	}, strings.TrimSuffix(client, path.Ext(client)))
	stem = strings.Trim(stem, "-")
	if stem == "" {
		return staged
	}

	return stem + ext
}

// Node renders the field.
func (f *FileUploadField) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	accept := slices.Clone(f.accepted)
	if f.image && len(accept) == 0 {
		accept = []string{"image/*"}
	}

	return f.node(at, "field.file-upload", wire.FileUploadProps{
		FieldProps:   f.props(at),
		Multiple:     f.multiple,
		MaxFiles:     f.maxFiles,
		Accept:       accept,
		MaxSize:      f.maxSize,
		Image:        f.image,
		Reorderable:  f.reorderable,
		Downloadable: f.downloadable,
		Openable:     f.openable,
	}), nil
}
