package proc

import (
	"io"

	"github.com/AIDevance/waykey-connectors/control"
)

func lines(r io.Reader, f func([]byte)) {
	_ = control.Lines(r, func(b []byte) error { f(b); return nil })
}
