package cmd

type Settings struct {
	Nix bool `json:"nix"`
}

type Files struct {
	Directories map[string]map[string]string
	RootFiles   map[string]string
}

type Template struct {
	Name        string `json:"name"`
	Description string `json:"desc"`
	InitCmd     string `json:"init_cmd"`
	Files       Files  `json:"files"`
}

type Config struct {
	Templates []Template `json:"templates"`
	Settings  Settings   `json:"settings"`
}
