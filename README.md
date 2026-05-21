# riftcheck

A fast, minimal CVE lookup tool. Give it a product and version, get back the CVEs that affect it — straight from the NVD.

## Installation

Clone the repo and install:

```bash
git clone https://github.com/Des1red/riftcheck
cd riftcheck
go run . --install
```

This builds the binary and installs it to `~/.local/bin/riftcheck`.

Make sure `~/.local/bin` is in your `$PATH`:

```bash
export PATH="$PATH:$HOME/.local/bin"
```

To update:

```bash
git pull
go run . --install
```

## Usage

```bash
riftcheck --target <product> --release <version>
```

Examples:

```bash
riftcheck --target nginx --release 1.10.1
riftcheck --target openssl --release 1.0.1
```

### Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--target` | `-t` | Target product name |
| `--release` | `-r` | Target version |
| `--timeout` | `-T` | Connection timeout (default 10s) |
| `--version` | `-v` | Show riftcheck version |
| `--install` | | Install or update riftcheck |
| `--uninstall` | | Uninstall riftcheck |