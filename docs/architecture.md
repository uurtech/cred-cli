# Architecture

## Overview

credcli is a single-binary Go application with zero external dependencies. It wraps the AWS CLI to provide an interactive shell for managing SSM Parameter Store secrets.

## Components

```
main()
  |
  +-- checkAWSCLI()         Verify aws binary exists
  +-- checkAWSCredentials() Verify credentials via sts:GetCallerIdentity
  +-- validName()           Validate customer name
  +-- runSession()          Interactive REPL loop
        |
        +-- printPrompt()   Render context-aware prompt
        +-- splitArgs()     Tokenize user input
        +-- parsePairs()    Parse key=value format
        |
        +-- Commands:
            +-- createEnv()    -> aws ssm put-parameter
            +-- envExists()    -> aws ssm get-parameter
            +-- storeParams()  -> aws ssm put-parameter (loop)
            +-- getParam()     -> aws ssm get-parameter --with-decryption
            +-- listParams()   -> aws ssm get-parameters-by-path (paginated)
            +-- listEnvs()     -> aws ssm get-parameters-by-path --recursive (paginated)
            +-- deleteParam()  -> aws ssm delete-parameter
```

## Data model

All data lives in AWS SSM Parameter Store under a fixed prefix:

```
/cred/{customer}/{environment}/.env       (String)    - environment marker
/cred/{customer}/{environment}/{key}      (SecureString) - actual secret
```

The `.env` marker parameter is a plain String with value `"created"`. It serves two purposes:
1. Allows `envs` to discover environments even if they have no secrets stored yet
2. Allows `use` to verify an environment exists before entering it

## State machine

The REPL has two states:

```
[Top Level]  --create/use-->  [Inside Environment]
customer>                     customer>env>
     ^                              |
     +-------exit------------------+
```

- **Top level**: `create`, `use`, `envs`, `help`, `exit` (quit) are available
- **Inside environment**: `store`, `get`, `list`, `delete`, `envs`, `help`, `exit` (back to top) are available

## AWS CLI dependency

credcli delegates all AWS API calls to the `aws` CLI binary via `os/exec`. This means:
- It inherits the full AWS credential chain (env vars, config file, instance profile, SSO, etc.)
- It requires no AWS SDK dependency
- AWS CLI must be installed separately
- AWS region is determined by the user's AWS CLI configuration

## Pagination

SSM `GetParametersByPath` returns max 10 results per page. Both `listParams` and `listEnvs` loop using `NextToken` to retrieve all results.

## Input validation

All customer, environment, and key names are validated against `^[a-zA-Z0-9_.\-]+$` before being used in SSM paths. This prevents:
- Path traversal (`../`)
- Empty names
- Characters that are invalid in SSM parameter names
- Whitespace injection
