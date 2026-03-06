# Command Reference

## Starting a session

```bash
cred <customer>
```

Opens an interactive shell scoped to the given customer. The customer name must match `[a-zA-Z0-9_.-]+`.

## create

```
customer> create <environment>
```

Creates a new environment and enters it. This writes a marker parameter at `/cred/{customer}/{env}/.env` to register the environment.

After creation, the prompt changes to `customer>env>` and environment commands become available.

Cannot be used while already inside an environment.

## use

```
customer> use <environment>
```

Enters an existing environment. Verifies the environment exists by checking for the `.env` marker parameter. If the environment doesn't exist, suggests using `create` instead.

Cannot be used while already inside an environment.

## store

```
customer>env> store key=value,key=value,...
```

Stores one or more key-value pairs as `SecureString` parameters in the current environment. Each pair is written separately; if one fails, others still proceed.

Key names are validated. Values can contain any characters except commas (which are used as the delimiter between pairs).

Examples:
```
store DB_HOST=localhost
store DB_HOST=db.prod.internal,DB_PORT=5432,DB_PASS=hunter2
```

## get

```
customer>env> get <key>
```

Retrieves and decrypts a single secret from the current environment. Prints the decrypted value to stdout.

## list

```
customer>env> list
```

Lists all key names in the current environment. Results are sorted alphabetically. The `.env` marker is excluded from the output. Handles pagination for environments with more than 10 keys.

## delete

```
customer>env> delete <key>
```

Deletes a single key from the current environment. The deletion is immediate and permanent.

## envs

```
customer> envs
customer>env> envs
```

Lists all environments for the current customer. Works from both top level and inside an environment. Results are sorted alphabetically. Handles pagination.

## exit

```
customer>env> exit    # returns to top level
customer> exit        # quits the program
```

When inside an environment, exits back to the top-level customer prompt. When at the top level, quits the program.

## help

```
customer> help
```

Prints a summary of available commands.

## --version / -v

```bash
cred --version
cred -v
```

Prints the version number and exits. Not available inside the interactive session.
