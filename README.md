# credcli

An interactive CLI for managing secrets in AWS Systems Manager Parameter Store, organized by customer and environment.

## What it does

credcli gives you a shell-like interface to store, retrieve, list, and delete encrypted credentials in AWS SSM Parameter Store. Secrets are organized in a hierarchy: `/cred/{customer}/{environment}/{key}`.

All values are stored as `SecureString` (KMS-encrypted). No secrets are stored locally.

## Prerequisites

- [Go 1.24+](https://go.dev/dl/) (to build from source)
- [AWS CLI v2](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html)
- AWS credentials configured (`aws configure`)
- IAM permissions for `ssm:PutParameter`, `ssm:GetParameter`, `ssm:GetParametersByPath`, `ssm:DeleteParameter`

## Installation

```bash
git clone https://github.com/youruser/credcli.git
cd credcli
go build -o cred .
```

Move the binary to your PATH:

```bash
sudo mv cred /usr/local/bin/
```

## Quick start

```bash
# Start a session for customer "acme"
cred acme

# Create an environment
acme> create prod

# Store secrets
acme>prod> store DB_HOST=db.example.com,DB_PASS=s3cret

# Retrieve a secret
acme>prod> get DB_PASS

# List all keys
acme>prod> list

# Delete a key
acme>prod> delete DB_PASS

# Exit environment
acme>prod> exit

# List all environments
acme> envs

# Quit
acme> exit
```

## Commands

| Command | Context | Description |
|---|---|---|
| `create <env>` | Top level | Create a new environment and enter it |
| `use <env>` | Top level | Enter an existing environment |
| `store key=val,...` | Inside env | Store one or more secrets as SecureString |
| `get <key>` | Inside env | Retrieve and decrypt a secret |
| `list` | Inside env | List all keys in the current environment |
| `delete <key>` | Inside env | Delete a key |
| `envs` | Any | List all environments for the customer |
| `help` | Any | Show available commands |
| `exit` | Any | Exit environment, or quit if at top level |

## SSM path structure

```
/cred/
  {customer}/
    {environment}/
      .env          # marker parameter (String)
      DB_HOST       # secret (SecureString)
      DB_PASS       # secret (SecureString)
      API_KEY       # secret (SecureString)
```

## Flags

| Flag | Description |
|---|---|
| `--version`, `-v` | Print version and exit |

## Name rules

Customer names, environment names, and key names must match `[a-zA-Z0-9_.-]+`. Path traversal characters and spaces are rejected.

## How it works

credcli is a thin wrapper around the AWS CLI. Each command translates to one or more `aws ssm` calls:

- `create` -> `aws ssm put-parameter` (creates a `.env` marker)
- `store` -> `aws ssm put-parameter --type SecureString` (per key)
- `get` -> `aws ssm get-parameter --with-decryption`
- `list` -> `aws ssm get-parameters-by-path` (with pagination)
- `delete` -> `aws ssm delete-parameter`
- `envs` -> `aws ssm get-parameters-by-path --recursive` (with pagination)

## License

MIT
