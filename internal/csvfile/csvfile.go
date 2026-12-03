// Package csvfile reads and writes the CSV files of exports and imports:
// part files written by queued jobs, joined into one file without holding
// it in memory.
package csvfile

import (
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"io"
	"strconv"
	"strings"

	"go.laravel.com/storage"
	"go.laravel.com/str"

	"github.com/florinp/tungsten/internal/upload"
)

// Writer writes CSV rows to a buffer, for one part file.
type Writer struct {
	buf bytes.Buffer
	w   *csv.Writer
}

// NewWriter returns an empty writer.
func NewWriter() *Writer {
	w := &Writer{}
	w.w = csv.NewWriter(&w.buf)

	return w
}

// Write writes one row. A cell that a spreadsheet would read as a formula
// is prefixed with a quote (CSV injection).
func (w *Writer) Write(row []string) error {
	safe := make([]string, len(row))
	for i, cell := range row {
		safe[i] = Escape(cell)
	}

	return w.w.Write(safe)
}

// Bytes returns what was written.
func (w *Writer) Bytes() ([]byte, error) {
	w.w.Flush()

	return w.buf.Bytes(), w.w.Error()
}

// Escape prefixes a cell that starts like a formula with a quote, so a
// spreadsheet shows it as text. Numbers such as -5 are left alone.
func Escape(cell string) string {
	if _, err := strconv.ParseFloat(cell, 64); err == nil {
		return cell
	}
	if cell != "" && strings.ContainsRune("=+-@\t\r", rune(cell[0])) {
		return "'" + cell
	}

	return cell
}

// Row encodes one row as a CSV line.
func Row(row []string) []byte {
	w := NewWriter()
	_ = w.Write(row)
	b, _ := w.Bytes()

	return b
}

// Join writes head followed by the files at parts, in order, to dst on
// disk, opening one part at a time. Missing parts are skipped.
func Join(ctx context.Context, disk *storage.Disk, dst string, head []byte, parts []string) error {
	return disk.WriteStream(ctx, dst, io.MultiReader(bytes.NewReader(head), &partsReader{ctx: ctx, disk: disk, parts: parts}))
}

type partsReader struct {
	ctx   context.Context
	disk  *storage.Disk
	parts []string
	cur   io.ReadCloser
}

func (r *partsReader) Read(p []byte) (int, error) {
	for {
		if r.cur == nil {
			if len(r.parts) == 0 {
				return 0, io.EOF
			}
			next := r.parts[0]
			r.parts = r.parts[1:]
			if ok, err := r.disk.Exists(r.ctx, next); err != nil {
				return 0, err
			} else if !ok {
				continue
			}
			f, err := r.disk.ReadStream(r.ctx, next)
			if err != nil {
				return 0, err
			}
			r.cur = f
		}
		n, err := r.cur.Read(p)
		if errors.Is(err, io.EOF) {
			r.cur.Close()
			r.cur = nil
			if n > 0 {
				return n, nil
			}
			continue
		}

		return n, err
	}
}

// NewReader returns a CSV reader of r that accepts rows of any length and
// loose quotes, as spreadsheets write them, and skips a UTF-8 byte order
// mark.
func NewReader(r io.Reader) *csv.Reader {
	br := bufio.NewReader(r)
	if bom, err := br.Peek(3); err == nil && bytes.Equal(bom, []byte{0xEF, 0xBB, 0xBF}) {
		_, _ = br.Discard(3)
	}
	cr := csv.NewReader(br)
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	cr.ReuseRecord = false

	return cr
}

// Header reads the first row of r, trimmed.
func Header(r io.Reader) ([]string, error) {
	row, err := NewReader(r).Read()
	if errors.Is(err, io.EOF) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for i := range row {
		row[i] = strings.TrimSpace(row[i])
	}

	return row, nil
}

// Chunks reads the rows of r after its header and returns their number
// and the byte offset where each chunk of size rows starts, so jobs can
// each seek to their own chunk.
func Chunks(r io.Reader, size int) (header []string, rows int, offsets []int64, err error) {
	br := bufio.NewReader(r)
	var skipped int64
	if bom, err := br.Peek(3); err == nil && bytes.Equal(bom, []byte{0xEF, 0xBB, 0xBF}) {
		_, _ = br.Discard(3)
		skipped = 3
	}
	cr := csv.NewReader(br)
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	header, err = cr.Read()
	if errors.Is(err, io.EOF) {
		return nil, 0, nil, nil
	}
	if err != nil {
		return nil, 0, nil, err
	}
	for i := range header {
		header[i] = strings.TrimSpace(header[i])
	}
	for {
		at := skipped + cr.InputOffset()
		row, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, 0, nil, err
		}
		if blank(row) {
			continue
		}
		if rows%size == 0 {
			offsets = append(offsets, at)
		}
		rows++
	}

	return header, rows, offsets, nil
}

func blank(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}

	return true
}

// ReadChunk calls fn with up to n non-blank rows of the file at path on
// disk, starting at byte offset.
func ReadChunk(ctx context.Context, disk *storage.Disk, path string, offset int64, n int, fn func(row []string) error) error {
	f, err := disk.ReadStream(ctx, path)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return err
	}
	cr := csv.NewReader(bufio.NewReader(f))
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	for read := 0; read < n; {
		row, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if blank(row) {
			continue
		}
		read++
		if err := fn(row); err != nil {
			return err
		}
	}

	return nil
}

// StagedHeaders returns the header row of the staged CSV file that the
// file upload field named field holds in value, or nil when it holds
// none. The staged file must belong to the user of ctx's stage.
func StagedHeaders(ctx context.Context, field string, value any) ([]string, error) {
	list, _ := value.([]any)
	if len(list) == 0 {
		return nil, nil
	}
	m, _ := list[0].(map[string]any)
	token, _ := m["token"].(string)
	if token == "" {
		return nil, nil
	}
	stage, ok := upload.From(ctx)
	if !ok {
		return nil, nil
	}
	claims, err := stage.Verify(ctx, field, token)
	if err != nil {
		return nil, nil
	}
	f, err := stage.Disk(ctx).ReadStream(ctx, claims.Path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return Header(io.LimitReader(f, 64<<10))
}

// ErrNoFile is returned by Claim for a value that holds no staged file of
// the user's.
var ErrNoFile = errors.New("csvfile: no staged file")

// Claim moves the staged file of the file upload field named field, whose
// state is value, to dir on the app's default disk, and returns its path
// there. The stage verifies the file was staged by the signed-in user for
// that field.
func Claim(ctx context.Context, field string, value any, dir string) (string, error) {
	list, _ := value.([]any)
	if len(list) == 0 {
		return "", ErrNoFile
	}
	m, _ := list[0].(map[string]any)
	token, _ := m["token"].(string)
	stage, ok := upload.From(ctx)
	if token == "" || !ok {
		return "", ErrNoFile
	}
	claims, err := stage.Verify(ctx, field, token)
	if err != nil {
		return "", ErrNoFile
	}
	from := stage.Disk(ctx)
	f, err := from.ReadStream(ctx, claims.Path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	dst := dir + "/" + str.ULID() + ".csv"
	if err := storage.From(ctx).WriteStream(ctx, dst, f); err != nil {
		return "", err
	}
	_ = from.Delete(ctx, claims.Path)

	return dst, nil
}
