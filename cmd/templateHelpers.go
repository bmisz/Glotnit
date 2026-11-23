package cmd

import (
	"encoding/binary"
	"io"
)

const (
	typeFile byte = 1
	typeDir byte = 2
	version byte = 1
)
var magic = []byte("GLOT")

// Writes a single file entry into the template.glot file.
// Structure: [filetype][nameLen uint32][name][size uint64][contents]
func glotWriteFile(contents io.Reader, w io.Writer, name string, filetype byte, size uint64) error {
	//1 is file 2 is dir
	if _, err := w.Write([]byte{filetype}); err != nil {
		return err
	}

	if err := binary.Write(w, binary.LittleEndian, uint32(len(name))); err != nil {
		return err
	}

	if _, err := io.WriteString(w, name); err != nil {
		return err
	}

	if err := binary.Write(w, binary.LittleEndian, size); err != nil {
		return err
	}

	if contents != nil { //Will be nil if dir
		if _, err := io.CopyN(w, contents, int64(size)); err != nil {
			return err
		}
	}

	return nil
}