package ssh

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

// closeTracker records whether Close was called. Regresses #1: UploadFile must
// close the remote file created by SFTPClient.Create.
type closeTracker struct {
	bytes.Buffer
	closed int
}

func (c *closeTracker) Close() error {
	c.closed++
	return nil
}

func TestCopyClose_closesWriter(t *testing.T) {
	src := bytes.NewBufferString("hello-upload")
	dst := &closeTracker{}
	n, err := copyClose(dst, src)
	if err != nil {
		t.Fatalf("copyClose: %v", err)
	}
	if n != 12 {
		t.Fatalf("copied %d, want 12", n)
	}
	if dst.closed != 1 {
		t.Fatalf("Close called %d times, want 1", dst.closed)
	}
	if dst.String() != "hello-upload" {
		t.Fatalf("payload %q", dst.String())
	}
}

func TestCopyClose_closesWriterOnCopyError(t *testing.T) {
	src := &errReader{err: errors.New("boom")}
	dst := &closeTracker{}
	_, err := copyClose(dst, src)
	if err == nil || err.Error() != "boom" {
		t.Fatalf("err=%v", err)
	}
	if dst.closed != 1 {
		t.Fatalf("Close called %d times after copy error, want 1", dst.closed)
	}
}

type errReader struct{ err error }

func (e *errReader) Read([]byte) (int, error) { return 0, e.err }

// Satisfy unused import in case io is needed by older go; keep test compiling.
var _ io.Reader = (*errReader)(nil)
