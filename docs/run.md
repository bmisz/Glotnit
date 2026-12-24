# Runner
Part of my ([Ben Misner](https:/github.com/bmisz)) reason for creating Glotnit was my lack of memorization for run commands. It's different for every language and framework. Glotnit attempts to unify it.

## Usage
### Running Single Files
Glotnit contains a runner map in `config.json` (found in user config directory) that contains [these file types](#default-single-file-runner-map) by default. Of course, these can all be edited by changing the config.json

```sh
glotnit run main.py
glotnit run main.c
glotnit run coolprog.go
glotnit run myScript.sh
```
As you can see it's one unified 'run' command for every file, this eliminates the need for memorization with minor setup.

### Running Projects
Glotnit will also run projects (in this example I will use a vite project).

```sh
glotnit run
```
This will attempt to run any saved runner command for the working directory that it was called from. If it does not exist it will use an interactive prompt:
![Interactive prompt](./images/Screenshot_2026-12-24-175048.png)

This runner command is stored in the `config.json` and can be changed by either manually editing the config or by running:
```sh
glotnit run add <command>
```
Which will add a runner command if none exists, or will overwrite an existing one.

::: tip
Run:
```sh
glotnit run print
```
to show what the run command is for the current working directory.
:::

### Double Dash (--)
Glotnit can pipe any extra, one off, commands into the stored run command for either single files or projects.

For example, if the stored run command for a project executed via `glotnit run` is:
```sh
npx vite
```
doing `glotnit run -- --port 1234` will run:
```sh
npx vite --port 1234
```

*Note: it is important that the double dash be the last argument and flag in the run command, everything that comes after it is piped inwards and will not have any affect on Glotnit itself.*


## Default Single File Runner Map
```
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
```