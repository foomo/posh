---
title: posh init
---

## posh init

Initialize a Project Oriented Shell

### Synopsis

Initialize (posh init) will create a new Project Oriented Shell with the appropriate structure.

Posh init must be run inside of a go module (please run "go mod init &lt;MODNAME&gt; first)"

```
posh init [flags]
```

### Options

```
      --dry[=true|false]        don't render files
  -h, --help[=true|false]       help for init
      --override[=true|false]   override existing files
```

### Options inherited from parent commands

```
      --agent[=true|false]      force agent mode: JSON output, no interactive prompts (default: auto-detected)
      --level string            set log level (default: info) (default "info")
      --no-color[=true|false]   disabled colors (default: false)
```

### SEE ALSO

* [posh](posh.md)	 - Project Oriented Shell (posh)

