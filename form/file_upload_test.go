package form

import (
	"testing"

	"github.com/florinp/tungsten/internal/upload"
)

func TestPreservedFilenamesTakeTheDetectedExtension(t *testing.T) {
	staged := "tungsten-tmp/abc/Rand0m.png"
	cases := map[string]string{
		"photo.png":            "photo.png",
		"page.html":            "page.png",
		"shell.php.png":        "shell-php.png",
		`C:\Users\me\cat.jpeg`: "cat.png",
		"../../etc/passwd":     "passwd.png",
		"no extension":         "no-extension.png",
		".htaccess":            "Rand0m.png",
		"???.png":              "Rand0m.png",
	}
	f := FileUpload("doc").PreserveFilenames()
	for client, want := range cases {
		if got := f.storedName(upload.Claims{Path: staged, Name: client}); got != want {
			t.Errorf("a file uploaded as %q is saved as %q, want %q", client, got, want)
		}
	}
	if got := FileUpload("doc").storedName(upload.Claims{Path: staged, Name: "page.html"}); got != "Rand0m.png" {
		t.Errorf("without PreserveFilenames the file is saved as %q, want its staged name", got)
	}
}
