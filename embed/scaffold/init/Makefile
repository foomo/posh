-include .makerc
.DEFAULT_GOAL:=help

# --- Config -----------------------------------------------------------------

POSH_PATH?=.posh
POSH_LEVEL?=info

# --- Helpers -----------------------------------------------------------------

.PHONY: bin/posh
# Builds posh and takes the git hash to detect changes
bin/posh: current=$(shell test -f bin/posh && bin/posh version || echo '')
bin/posh: version=$(shell git ls-files -s .posh | git hash-object --stdin)
bin/posh: commitHash=$(shell git rev-parse HEAD)
bin/posh: buildTimestamp=$(shell date +%s)
bin/posh: ldflags=\
	-X github.com/foomo/posh/internal/version.Version=${version} \
	-X github.com/foomo/posh/internal/version.CommitHash=${commitHash} \
	-X github.com/foomo/posh/internal/version.BuildTimestamp=${buildTimestamp}
bin/posh:
	@if [ "${current}" != "${version}" ]; then \
  	echo "rebuilding shell ('${current}' != '${version}')" && \
  	cd ${POSH_PATH} && go mod tidy && go build -trimpath -ldflags="${ldflags}" -o "../bin/posh" main.go; \
  fi

# --- Targets -----------------------------------------------------------------

### Tasks

.PHONY: clean
## Remove built targets
clean:
	@rm -f bin/*

.PHONY: config
## Print posh config
config: bin/posh
	@bin/posh config --level ${POSH_LEVEL}

.PHONY: brew
## Install project specific packages
brew: bin/posh
	@bin/posh brew --level ${POSH_LEVEL}

.PHONY: require
## Validate dependencies
require: bin/posh
	@bin/posh require --level ${POSH_LEVEL}

.PHONY: shell
## Start the interactive project shell
shell: require brew
	@bin/posh prompt --level ${POSH_LEVEL}

.PHONY: shell.build
## Build the interactive project shell
shell.build: clean bin/posh

.PHONY: shell.rebuild
## Build and start the interactive project shell
shell.rebuild: shell.build shell

### Utils

.PHONY: help
# https://patorjk.com/software/taag/#p=display&f=Tmplr&t=posh&x=none&v=4&h=4&w=80&we=false
help: g=\033[0;32m
help: b=\033[0;34m
help: w=\033[0;90m
help: e=\033[0m
## Show help text
help:
	@echo "$(g)"
	@echo "     ┓"
	@echo "┏┓┏┓┏┣┓"
	@echo "┣┛┗┛┛┛┗"
	@echo "┛"
	@echo "with ❤ foomo by bestbytes"
	@echo "$(e)"
	@echo "$(b)Usage:$(e)\n  make [task]"
	@awk '{ \
		if($$0 ~ /^### /){ \
			if(help) printf "  %-21s $(w)%s$(e)\n\n", cmd, help; help=""; \
			printf "$(b)\n%s:$(e)\n", substr($$0,5); \
		} else if($$0 ~ /^[a-zA-Z0-9._-]+:/){ \
			cmd = substr($$0, 1, index($$0, ":")-1); \
			if(help) printf "  %-21s $(w)%s$(e)\n", cmd, help; help=""; \
		} else if($$0 ~ /^##/){ \
			help = help ? help "\n                        " substr($$0,3) : substr($$0,3); \
		} else if(help){ \
			print "\n                        $(w)" help "$(e)\n"; help=""; \
		} \
	}' $(MAKEFILE_LIST)
	@echo ""
