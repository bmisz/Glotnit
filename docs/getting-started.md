# Getting Started

This page outlines a basic usage of Glotnit.

## Generating your first template

1. **Create a directory that will be the template for what Glotnit will load in the future.**

Here I make a directory called MyFirstTemplate that contains files.
```
MyFirstTemplate/
├─ main.c
├─ README.md
├─ AwesomeSubDir/
│  ├─ CoolSubDirContents.txt

```
The contents of each file is irrelevant to this example, and can be whatever you wish.

2. **Generate the template**

Change directory into MyFirstTemplate and execute:
```sh
glotnit generate . MyFirstTemplate --description "My first template with glotnit!"
```
::: info
Your template is saved into a .glot file in your user's config directory (on Linux this is ~/.config/glotnit). A .glot file is not intended to be human readable and contains the structure and contents of your template.
:::

3. **Initializing your template**

To use your template, change directory into an empty directory and run:
```sh
glotnit init MyFirstTemplate
```
Now the contents of your template are loaded into your current working directory and you're ready to start coding. Without the need to write boilerplate more than once!

Glotnit also does you the favor of initializing your favorite version control system (by default git) into a project you initialize.

::: tip
Run:
```sh
glotnit init MyFirstTemplate --vcs none
```
if you wish to skip version control systems for this project.
:::

::: info
See [Settings](./settings) for a guide on how to change your default version control system.
:::