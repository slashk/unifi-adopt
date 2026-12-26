# unifi-adopt

## Usage

```bash
Monitor your Ubiqiti WAPs to ensure that stay connected to your Unifi server.
This tool will read a config file (defaults to ~/.unifi-adopt) and query each WAP configured
by SSHing to it and set the inform-url to your configuration.

Usage:
  unifi-adopt [flags]
  unifi-adopt [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command
  version     Prints the current version

Flags:
  -c, --config string           config file (default "$HOME/.unifi-adopt")
  -d, --debug[=true|false]      debug to see all network calls
  -h, --help[=true|false]       help for unifi-adopt
  -p, --pushover[=true|false]   send pushover messages on all actions
  -t, --toggle[=true|false]     Help message for toggle

Use "unifi-adopt [command] --help" for more information about a command.
```

### version

```bash
1.4.0, commit b5bf3d0, built at 2026-12-26T23:48:07Z
```
