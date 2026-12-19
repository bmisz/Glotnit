# Settings

Glotnit offers easy access to your settings using `glotnit config...` No need to manually edit a config.json!
::: info
Although, you can manually edit the json if you wish, it is saved in the user config directory.
Linux: `~/.config/glotnit/config.json`
Windows: `%appdata%/glotnit/config.json`
:::

## Changing Settings
```sh
glotnit config set <setting> <value>
```

### Example
```sh
glotnit config set vcs none
```
This sets the default version control system to none. In this case Glotnit will never attempt to initialize a vcs.

## Viewing current settings
```sh
glotnit config list
```
Shows each setting and it's corresponding value.

adding the `-v or --versbose` flag also displays what each setting does, because names alone can be ambiguous.