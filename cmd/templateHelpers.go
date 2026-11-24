package cmd

import (
	"bufio"
	"encoding/binary"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	typeFile byte = 1
	typeDir  byte = 2
	version  byte = 1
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

func glotWriteFolder(inputDir string, out io.Writer) error {
	w := bufio.NewWriter(out)

	if _, err := w.Write(magic); err != nil {
		return err
	}
	if err := w.WriteByte(version); err != nil {
		return err
	}

	err := filepath.WalkDir(inputDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(inputDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil //Skips root
		}
		rel = filepath.ToSlash(rel)

		if d.IsDir() {
			return glotWriteFile(nil, w, rel, typeDir, 0)
		}

		if !d.Type().IsRegular() {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		return glotWriteFile(f, w, rel, typeFile, uint64(info.Size()))
	})
	if err != nil {
		return err
	}

	return w.Flush()
}

func saveTemplate(name string, inputDir string) error {
	configDirPath, err := getConfigDirPath()
	if err != nil {
		return err
	}
	templateDirPath := filepath.Join(configDirPath, "glotnit", "templates")

	if err := os.MkdirAll(templateDirPath, 0o755); err != nil {
		return err
	}

	newTemplatePath := filepath.Join(templateDirPath, name+".glot")

	out, err := os.Create(newTemplatePath)
	if err != nil {
		return err
	}
	if err := glotWriteFolder(inputDir, out); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return nil
}
