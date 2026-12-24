# Generate
*Create a template!*

## Usage
Generate just takes a copy of a directory that has already been constructed and makes a representation of it into a single file stored into the user configuration directory.

The command is structured like this:
```sh
glotnit generate [folderpath] [name] [flags]
```
**[folderpath]** = The path to the directory that glotnit is copying from. (If you are working inside that directory it will be ".")

**[name]** = The name of the template.

**[flags]** = extra arguments.

### Flags
Flags are an important part of the generate command. Generate currently offers two flags to use.
#### Description

The first is the description flag:
```sh
glotnit generate . myTemplate --description "This is an example template!"
```
This creates a template named my template copying from the current working directory.
::: tip
Use `-d` as shorthand for --description.
:::
#### Initializer Command
The initializer command (`--init-command <command> || -i <command>`) is an important part of glotnit templates. Glotnit was never meant to replace things like npm when creating things like vite apps. It is not advisable to copy a template from a fresh vite init as it will be behind when vite is updated.

To solve this Glotnit runs an init command of your choice. Use:

```sh
glotnit generate . myTemplate -i "echo 'hello world'"
```

No when 'myTemplate' is initialized `echo 'hello world' will be ran automatically.
([See glotnit init page](./init))

### Blank Templates
Sometimes there is a need to have no actual text that needs to be transferred and only an init command to be run.

In this case glotnit can create blank templates that do not copy from any directory, and only contain an init command.

Just put the word "blank" in the place of [folderpath]:

```sh
glotnit generate blank myBlankTemplate -i "npm create vite@latest"
```
