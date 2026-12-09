package resp

import (
	"bufio"
	"errors"
	"fmt"
	"io"
)

type Decoder struct {
	br      *bufio.Reader
	maxBulk int
}

const maxBulkLen = 8 << 20

func NewDecoder(r io.Reader, maxBulk int) *Decoder {
	return &Decoder{br: bufio.NewReader(r), maxBulk: maxBulk}
}

func (d *Decoder) readLine() ([]byte, error) {
	line, err := d.br.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		return nil, fmt.Errorf("[ERROR]: buffer full, input command too large")
	}
	if err != nil {
		return nil, err
	}
	if len(line) < 2 || line[len(line)-2] != '\r' {
		return nil, fmt.Errorf("[ERROR]: malformed frame")
	}

	return line[:len(line)-2], nil
}
