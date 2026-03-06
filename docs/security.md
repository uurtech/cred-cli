# Security Model

## Encryption

All secrets are stored as `SecureString` parameters in AWS SSM Parameter Store. By default, SSM encrypts these using the AWS-managed `aws/ssm` KMS key. You can configure a custom KMS key via AWS CLI configuration if needed.

Environment markers (`.env`) are stored as plain `String` parameters since they contain no sensitive data.

## Credential handling

- credcli never stores credentials locally
- credcli never logs or caches secret values
- All AWS API calls are delegated to the AWS CLI, which manages credential resolution
- Secret values exist in process memory only during retrieval and are printed to stdout immediately

## AWS credential chain

Since credcli uses the AWS CLI, it inherits the standard credential resolution order:
1. Environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`)
2. AWS config/credentials files (`~/.aws/config`, `~/.aws/credentials`)
3. AWS SSO
4. EC2 instance metadata / ECS task role
5. Other credential providers configured in your AWS CLI

## Required IAM permissions

Minimum IAM policy for full credcli functionality:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "ssm:PutParameter",
        "ssm:GetParameter",
        "ssm:GetParametersByPath",
        "ssm:DeleteParameter"
      ],
      "Resource": "arn:aws:ssm:*:*:parameter/cred/*"
    },
    {
      "Effect": "Allow",
      "Action": "sts:GetCallerIdentity",
      "Resource": "*"
    }
  ]
}
```

You can scope this further by restricting the `Resource` to specific customers or environments:
```
arn:aws:ssm:us-east-1:123456789012:parameter/cred/acme/*
```

## Input validation

All user-supplied names (customer, environment, key) are validated against `^[a-zA-Z0-9_.\-]+$`. This prevents:

- **Path traversal**: Names like `../other-customer` are rejected
- **SSM path injection**: Special characters that could alter the parameter path are rejected
- **Empty names**: Blank strings are rejected

## Threat model

### In scope
- Unauthorized access to secrets: mitigated by AWS IAM policies
- Accidental path traversal: mitigated by input validation
- Data at rest encryption: handled by SSM SecureString + KMS

### Out of scope
- Local terminal security (shoulder surfing, terminal history)
- AWS account compromise
- Compromised AWS CLI binary

## Recommendations

1. Use a dedicated KMS key per customer for secret isolation
2. Scope IAM policies to specific customer paths
3. Enable AWS CloudTrail to audit all SSM parameter access
4. Use AWS SSO or short-lived credentials instead of long-lived access keys
5. Clear terminal history after sessions with sensitive data
