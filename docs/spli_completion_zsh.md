## spli completion zsh

Generate the autocompletion script for zsh

### Synopsis

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(spli completion zsh)

To load completions for every new session, execute once:

#### Linux:

	spli completion zsh > "${fpath[1]}/_spli"

#### macOS:

	spli completion zsh > $(brew --prefix)/share/zsh/site-functions/_spli

You will need to start a new shell for this setup to take effect.


```
spli completion zsh [flags]
```

### Options

```
  -h, --help[=true|false]              help for zsh
      --no-descriptions[=true|false]   disable completion descriptions
```

### SEE ALSO

* [spli completion](spli_completion.md)	 - Generate the autocompletion script for the specified shell

