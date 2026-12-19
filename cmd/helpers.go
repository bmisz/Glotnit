/*
This entire file is just helper functions that are called else where in the project.
No code is executed in this file.
*/
package cmd

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	typeFile byte = 1
	typeDir  byte = 2
	version  byte = 1
)

var magic = []byte("GLOT")

func getConfigDirPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return dir, nil
}
func getConfigFilePath() (string, error) {
	dir, err := getConfigDirPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "glotnit", "config.json"), nil
}

// Returns A pointer to the users current config loaded in config.json
func getConfig() (*Config, error) {
	path, err := getConfigDirPath()
	if err != nil {
		return nil, fmt.Errorf("error getting config directory path: %w", err)
	}
	configFile := filepath.Join(path, "glotnit", "config.json")
	data, err := os.ReadFile(configFile)
	extmap := map[string]string{
		".py":    "python $fileName",
		".js":    "node $fileName",
		".mjs":   "node $fileName",
		".ts":    "npx tsx $fileName",
		".go":    "go run $fileName",
		".rs":    "rustc $fileName -o $name && ./$name",
		".c":     "gcc $fileName -o $name && ./$name",
		".cpp":   "g++ $fileName -o $name && ./$name",
		".java":  "java $fileName",
		".kt":    "kotlinc $fileName -include-runtime -d $name.jar && java -jar $name.jar",
		".cs":    "dotnet run $fileName",
		".rb":    "ruby $fileName",
		".php":   "php $fileName",
		".pl":    "perl $fileName",
		".lua":   "lua $fileName",
		".sh":    "bash $fileName",
		".ps1":   "pwsh -File $fileName",
		".swift": "swift $fileName",
		".dart":  "dart run $fileName",
		".zig":   "zig run $fileName",
		".nim":   "nim r $fileName",
		".jl":    "julia $fileName",
		".r":     "Rscript $fileName",
		".ex":    "elixir $fileName",
		".exs":   "elixir $fileName",
		".hs":    "runghc $fileName",
	}
	if errors.Is(err, os.ErrNotExist) {
		defaultConfig := Config{
			Templates: []Template{},
			Settings: Settings{
				Nix:                  false,
				VersionControlSystem: "git",
			},
			RunnerMap:    make(map[string]string),
			ExtensionMap: extmap,
		}
		b, err := json.MarshalIndent(defaultConfig, "", "\t")
		if err != nil {
			return nil, err
		}
		glotnitConfigDir := filepath.Join(path, "glotnit")
		if err := os.MkdirAll(glotnitConfigDir, 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(glotnitConfigDir, "config.json"), b, 0o644); err != nil {
			return nil, err
		}

		return &defaultConfig, nil
	}

	var cfg Config
	if len(data) > 0 {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, err
		}
	}
	return &cfg, nil
}

// Executes a command in the terminal using exec.Cmd.
// Method of execution is different from windows and unix
func executeCommand(command string, extra []string) error {
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		fullcommand := strings.Join(append([]string{command}, extra...), " ")
		c = exec.Command("cmd", "/C", fullcommand)
	} else {
		args := append([]string{"-c", command + ` "$@"`, "sh"}, extra...)
		c = exec.Command("sh", args...)
	}
	c.Stdout = os.Stdout
	c.Stdin = os.Stdin
	c.Stderr = os.Stderr

	if err := c.Run(); err != nil {
		return fmt.Errorf("%w", err)
	}
	return nil
}

// Writes a single file entry into the template.glot file.
// Structure:
// [filetype] (1 byte)
// [nameLen uint32]
// [name]
// [size uint64]
// [contents]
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

// Writes an entire folder into the template.glot file.
// [header] (4 bytes magic)(1 byte version)
// [singlefilestructure] (see comment above glotWriteFile())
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

// Loads a template into outputDir reading from ~/.config/glotnit/templates/name.glot or equivalent.
func loadTemplate(name string, outputDir string) error {
	configDirPath, err := getConfigDirPath()
	if err != nil {
		return err
	}
	glotfilePath := filepath.Join(configDirPath, "glotnit", "templates", name)

	in, err := os.Open(glotfilePath + ".glot")
	if err != nil {
		return err
	}
	defer in.Close()
	r := bufio.NewReader(in)

	header := make([]byte, 5)
	if _, err := io.ReadFull(r, header); err != nil {
		return err
	}

	if !bytes.Equal(header[:4], magic) {
		return errors.New(Failure.Sprint("cannot read file without extension .glot"))
	}

	if header[4] != version {
		return fmt.Errorf("unsupported glotfile version %d", header[4])
	}

	for {
		t, err := r.ReadByte()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		var nameLen uint32
		if err := binary.Read(r, binary.LittleEndian, &nameLen); err != nil {
			return err
		}
		nameBytes := make([]byte, nameLen)
		if _, err := io.ReadFull(r, nameBytes); err != nil {
			return err
		}
		name := string(nameBytes)

		var size uint64
		if err := binary.Read(r, binary.LittleEndian, &size); err != nil {
			return err
		}

		if !filepath.IsLocal(filepath.FromSlash(name)) {
			return errors.New(Failure.Sprintf("unsafe path: %s", name))
		}

		dest := filepath.Join(outputDir, filepath.FromSlash(name))

		switch t {
		case typeDir:
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return err
			}
		case typeFile:
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			f, err := os.Create(dest)
			if err != nil {
				return err
			}

			_, err = io.CopyN(f, r, int64(size))
			if err != nil {
				return err
			}
			if err := f.Close(); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unknown entry type %d", t)
		}
	}
}

func writeConfig(newConfig *Config) error {
	configFilePath, err := getConfigFilePath()
	if err != nil {
		return err
	}

	b, err := json.MarshalIndent(newConfig, "", "\t")
	if err != nil {
		return err
	}

	if err := os.WriteFile(configFilePath, b, 0o644); err != nil {
		return err
	}

	return nil
}

func loadRepoTemplate(template string) error {
	// This function could be done in a better way using the respective tar, curl, gzip packages,
	// but this is what I am going to do for now

	switch runtime.GOOS {
	case "linux":
		if err := executeCommand("curl -L https://github.com/bmisz/Glotnit/tarball/feature/repo-templates | tar -xz --wildcards --strip-components=3 '*/templates/"+template+"'", nil); err != nil {
			return err
		}

	case "darwin":
		fmt.Println("to be implemented")
	case "windows":
		fmt.Println("to be implemented")
	default:
		Failure.Printf("Repo templates are not supported on %s\n", runtime.GOOS)
	}

	// curl -L https://github.com/bmisz/Glotnit/tarball/main | tar -xz --wildcards --strip-components=3 "*/templates/<TEMPLATE>"

	return nil
}
