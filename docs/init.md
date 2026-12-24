C# Template Initializer

As per the [previous page on generate](./generate.md), it is assumed the person reading this page has a template created.

## Usage
```sh
glotnit init [template] [flags]
```
Where [template] is the name of the template you wish to load into your current working directory.

As of now, `glotnit init` cannot be pointed at another directory, and will only load into your current working directory. So the work flow will usually go like this:

```sh
mkdir myProject
glotnit init myTemplate
```

::: info
Glotnit's init command also initializes a version control system such as git automatically. To avoid this append the `--vcs none` flag

Also see the [settings](./settings.md) page to see about changing your default vcs.
:::

### Flags

#### Force
`glotnit init` will not work if the current working directory is not empty. To override this use `-f || --force`

::: danger
The force flags behavior is not tested and can potentially overwrite files. Always double check what directory it is being called from to avoid any damages.

The force flag is intended to be used in scenarios where there is an extra file in the directory, like a flake.nix, that will not be carried over with the template.
:::

#### No Init Command
As seen on the [generate](./generate.md) page, glotnit will automatically run any initializer command specified with the template.

To not run the initializer command, but to still initialize the files and structure of the template, run `-n || --no-init-command`:
```sh
glotnit init myTemplate -n
```

#### Version Control System
See above for info.
```sh
glotnit init myTemplate --vcs git
```
::: info
#### Supported VCS:
- Git
- Jujutsu
- Mercurial
- None