package cmd

import (
	"strings"
	"testing"
)

func TestUploadNotice4402(t *testing.T) {
	path := t.TempDir() + "/quote.pdf"
	writeFile(t, path, "bytes")
	out, _, err := runCLI(t, replyJSON(201, `{"id":7,"title":"quote.pdf","processing_status":"complete","message":"File uploaded successfully Pages 2 and 5 contain only an image and were not read."}`), "-p", "proj", "file", "upload", path)
	if err != nil || !strings.Contains(out, "Pages 2 and 5 contain only an image and were not read.") {
		t.Fatalf("%v %q", err, out)
	}
}
