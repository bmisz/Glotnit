# Glotnit
<img width="200" height="200" alt="logo" src="https://github.com/user-attachments/assets/32cf8490-12b1-4886-b5be-16e9c761ca3e" />

Have your personal scaffolding ready in seconds.

## Contents
* [Description](#description)
* [Installation](#installation)
    * [Windows](#windows)
    * [Mac](#macos)
    * [Linux](#linux)
        * [NixOS](#nixos)
   * [Build from source](#build-from-source)
* [Usage](#usage)
* [Philosophy](#philosophy-and-background)
    * [Background](#background)
    * [Philosophy](#philosophy)

## Description
Glotnit is a project initializer and runner for any language or framework. You store your project templates or project initialization commands into Glotnit, and then all it takes is `glotnit init` to start a new project and `glotnit run` to run it. In a completely customizable way.

## Installation

### Windows

### MacOS

### Linux

#### Nixos

### Build from source
**Requirements**
* [golang](https://go.dev/dl/)

**Steps:**

1. Clone the repo `git clone https://github.com/bmisz/Glotnit.git`
2. `cd Glotnit`
3. `go install`

## Usage
Try `glotnit --help` or visit [docsurl] for usage examples.

## Philosophy and Background

### Background
This project initially started as a shell script I just used to load my flake templates that I made into directories. Since then I fell in love with the idea of project templates, like a portable project scaffolding you can just load anywhere quickly at any time. This project was heavily inspired by things like `uv init` or `npm create vite@latest`, but what these things were always hard to remember for me as someone who was constantly trying new frameworks or moving projects. And so Glotnit was born. Then I thought: "If I can now initialize any project under Glotnit, why not run any project?" So glotnit also became a runner wrapper.

### Philosophy
Glotnit is not a tool out to replace your wrench (pnpm, cargo, or uv) it is simply a toolbox that organizes your tools and blueprints. It is a wrapper. Glotnit connects all these tools into one unified interface, so the `run` command does the same thing whether you are working in Python or C.
