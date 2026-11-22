package cmd

import "github.com/fatih/color"

var (
	Note     = color.RGB(145, 152, 161)
	Success  = color.RGB(115, 201, 115)
	Failure  = color.RGB(170, 21, 38)
	Info     = color.RGB(62, 62, 189)
	Heading  = color.RGB(42, 150, 184).Add(color.Bold)
	ListItem = color.RGB(255, 255, 255)
)

type Settings struct {
	Nix                  bool   `json:"nix"`
	VersionControlSystem string `json:"vcs"`
}

type Files struct {
	Directories map[string]map[string]string `json:"directories"`
	RootFiles   map[string]string            `json:"root_files"`
}

type Template struct {
	Name        string `json:"name"`
	Description string `json:"desc"`
	InitCmd     string `json:"init_cmd"`
	Files       Files  `json:"files"`
}

type Config struct {
	Templates    []Template        `json:"templates"`
	Settings     Settings          `json:"settings"`
	RunnerMap    map[string]string `json:"runner_map"`
	ExtensionMap map[string]string `json:"extension_map"`
}
