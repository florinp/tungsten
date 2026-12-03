package tungstentest

import (
	"bytes"
	"encoding/json/v2"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"

	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// File is a file to upload, such as File("report.pdf", content).
type File struct {
	Name    string
	Content []byte
}

// NewFile returns a file named name with content.
func NewFile(name string, content []byte) File { return File{Name: name, Content: content} }

// Image returns a PNG image named name, of width by height pixels.
func Image(name string, width, height int) File {
	var content bytes.Buffer
	if err := png.Encode(&content, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		panic("tungstentest: encoding an image: " + err.Error())
	}

	return File{Name: name, Content: content.Bytes()}
}

// Upload uploads files to the file upload field at path, as picking them
// does: each goes to the panel's uploads endpoint, which stages it, and is
// added to the field's state. The test fails if an upload is refused; use
// UploadResponse to test refusals.
func (f *FormTester) Upload(path string, files ...File) *FormTester {
	f.p.t.Helper()

	for _, file := range files {
		res := f.UploadResponse(path, file)
		if res.Status != http.StatusOK {
			f.p.t.Fatalf("tungstentest: uploading %s to %q answered %d:\n%s", file.Name, path, res.Status, excerpt(res.Body))
		}
		var staged wire.UploadedFile
		if err := json.Unmarshal([]byte(res.Body), &staged); err != nil {
			f.p.t.Fatalf("tungstentest: the upload response doesn't decode: %v", err)
		}
		current, _ := schema.State(f.state).Path(path)
		list, _ := current.([]any)
		item := map[string]any{"token": staged.Token, "name": staged.Name, "size": staged.Size, "mime": staged.Mime}
		if !f.multiple(path) {
			list = nil
		}
		schema.State(f.state).Set(path, append(slices.Clip(list), item))
	}

	return f
}

// UploadResponse sends file to the uploads endpoint for the field at path,
// and returns the response without changing the form's state.
func (f *FormTester) UploadResponse(path string, file File) *webtest.Response {
	f.p.t.Helper()

	p, ok := f.place(path)
	if !ok {
		f.p.t.Fatalf("tungstentest: the form has no field %q", path)
	}

	return f.p.upload(wire.UploadRequest{PageRef: f.pageRef(), Schema: "form", Field: p.node.ID, State: f.state}, file)
}

func (f *FormTester) multiple(path string) bool {
	p, ok := f.place(path)
	if !ok {
		return false
	}
	var props wire.FileUploadProps
	DecodeProps(f.p.t, p.node, &props)

	return props.Multiple
}

// upload posts a file to the uploads endpoint, as the browser's form data
// request does.
func (p *PanelTester) upload(u wire.UploadRequest, file File) *webtest.Response {
	p.t.Helper()

	request, err := json.Marshal(u)
	if err != nil {
		p.t.Fatalf("tungstentest: %v", err)
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("request", string(request)); err != nil {
		p.t.Fatalf("tungstentest: %v", err)
	}
	part, err := form.CreateFormFile("file", file.Name)
	if err == nil {
		_, err = part.Write(file.Content)
	}
	if err == nil {
		err = form.Close()
	}
	if err != nil {
		p.t.Fatalf("tungstentest: %v", err)
	}

	r := httptest.NewRequest(http.MethodPost, p.path+"/-/uploads", &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	r.Header.Set("Accept", "application/json")
	r.Header.Set("X-Requested-With", "XMLHttpRequest")

	return p.client.Do(r)
}

// DiscardUpload removes the staged file at index from the file upload
// field at path, as its remove button does: the staged file is deleted on
// the server, and the item leaves the state.
func (f *FormTester) DiscardUpload(path string, index int) *FormTester {
	f.p.t.Helper()

	current, _ := schema.State(f.state).Path(path)
	list, _ := current.([]any)
	if index < 0 || index >= len(list) {
		f.p.t.Fatalf("tungstentest: %s has no file %d", path, index)
	}
	item, _ := list[index].(map[string]any)
	if token, _ := item["token"].(string); token != "" {
		r := httptest.NewRequest(http.MethodDelete, f.p.path+"/-/uploads/"+token, nil)
		r.Header.Set("Accept", "application/json")
		r.Header.Set("X-Requested-With", "XMLHttpRequest")
		if res := f.p.client.Do(r); res.Status != http.StatusNoContent {
			f.p.t.Fatalf("tungstentest: discarding a staged file answered %d:\n%s", res.Status, excerpt(res.Body))
		}
	}
	schema.State(f.state).Set(path, append(list[:index:index], list[index+1:]...))

	return f
}

// Options is the answer to a search of a select's options.
type Options struct {
	t      testingT
	field  string
	result wire.OptionsResult
}

type testingT interface {
	Helper()
	Errorf(format string, args ...any)
}

// SearchOptions searches the options of the select at path on the server,
// as typing search into it does. The test fails unless the server answers.
func (f *FormTester) SearchOptions(path, search string) *Options {
	f.p.t.Helper()

	res := f.SearchOptionsResponse(path, search)
	if res.Status != http.StatusOK {
		f.p.t.Fatalf("tungstentest: searching the options of %q answered %d:\n%s", path, res.Status, excerpt(res.Body))
	}
	o := &Options{t: f.p.t, field: path}
	if err := json.Unmarshal([]byte(res.Body), &o.result); err != nil {
		f.p.t.Fatalf("tungstentest: the options don't decode: %v", err)
	}

	return o
}

// SearchOptionsResponse sends a search of the options of the select at
// path, and returns the response.
func (f *FormTester) SearchOptionsResponse(path, search string) *webtest.Response {
	f.p.t.Helper()

	p, ok := f.place(path)
	if !ok {
		f.p.t.Fatalf("tungstentest: the form has no field %q", path)
	}
	body, err := json.Marshal(wire.OptionsRequest{PageRef: f.pageRef(), Schema: "form", Field: p.node.ID, Search: search, State: f.state})
	if err != nil {
		f.p.t.Fatalf("tungstentest: %v", err)
	}

	return f.p.sendJSON(f.p.path+"/-/options", body)
}

// Result returns the options and whether more match.
func (o *Options) Result() wire.OptionsResult { return o.result }

// AssertOptions fails the test unless the options are labelled labels, in
// order.
func (o *Options) AssertOptions(labels ...string) *Options {
	o.t.Helper()

	got := make([]string, len(o.result.Options))
	for i, opt := range o.result.Options {
		got[i] = opt.Label
	}
	if !slices.Equal(got, labels) {
		o.t.Errorf("tungstentest: the options of %q are %q, want %q", o.field, got, labels)
	}

	return o
}

// AssertHasMore fails the test unless more options match than were sent.
func (o *Options) AssertHasMore() *Options {
	o.t.Helper()

	if !o.result.HasMore {
		o.t.Errorf("tungstentest: the options of %q are complete, want more", o.field)
	}

	return o
}

// SearchOptions searches the options of the select at path in the top
// modal's form on the server, as typing search into it does.
func (a *ActionTester) SearchOptions(path, search string) *Options {
	p := a.page.tester()
	p.t.Helper()

	if len(a.frames) == 0 {
		p.t.Fatalf("tungstentest: no modal is open")
	}
	top := a.top()
	id := ""
	walkNodes(top.mount.Form, func(n wire.Node) {
		if n.Path == path && id == "" {
			id = n.ID
		}
	})
	if id == "" {
		p.t.Fatalf("tungstentest: the modal has no field %q", path)
	}
	call := a.call()
	body, err := json.Marshal(wire.OptionsRequest{PageRef: a.pageRef(), Schema: top.mount.Schema, Field: id, Search: search, State: top.state, Mounted: &call})
	if err != nil {
		p.t.Fatalf("tungstentest: %v", err)
	}
	res := p.sendJSON(p.path+"/-/options", body)
	if res.Status != http.StatusOK {
		p.t.Fatalf("tungstentest: searching the options of %q answered %d:\n%s", path, res.Status, excerpt(res.Body))
	}
	o := &Options{t: p.t, field: path}
	if err := json.Unmarshal([]byte(res.Body), &o.result); err != nil {
		p.t.Fatalf("tungstentest: the options don't decode: %v", err)
	}

	return o
}
