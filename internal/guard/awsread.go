package guard

import (
	"slices"
	"strings"
)

// An aws command that only reads (describe, list, get, logs, s3 ls…) needs no
// confirmation, whatever profile it uses: reading production changes nothing, and asking
// for every look stalls the sessions that diagnose it. What does not read, what the guard
// does not recognise, and the reads that hand out secrets or credentials still ask.

// awsGlobalValued are the AWS CLI's global options that take a value.
var awsGlobalValued = []string{
	"--profile", "--region", "--output", "--query", "--endpoint-url", "--color",
	"--ca-bundle", "--cli-read-timeout", "--cli-connect-timeout", "--cli-binary-format",
}

// awsGlobalFlags are the AWS CLI's global options that take no value. --cli-auto-prompt
// is left out on purpose: it opens an interactive prompt, where any command can be built.
var awsGlobalFlags = []string{
	"--debug", "--no-verify-ssl", "--no-paginate", "--no-sign-request", "--no-cli-pager",
	"--no-cli-auto-prompt", "--version",
}

// awsSecretReads are reads that hand out a secret or a credential: "service operation",
// or "service operation*" for every operation that starts so.
var awsSecretReads = []string{
	"secretsmanager get-secret-value",
	"ecr get-login-password", "ecr get-authorization-token",
	"ecr-public get-login-password", "ecr-public get-authorization-token",
	"codeartifact get-authorization-token",
	"eks get-token",
	"sts assume-role*", "sts get-session-token", "sts get-federation-token",
	"sso get-role-credentials",
	"cognito-identity get-credentials-for-identity", "cognito-identity get-open-id-token*",
	"lambda get-function", "lambda get-function-configuration",
	"s3api get-object",
	"ec2 get-password-data",
	"lightsail get-instance-access-details", "lightsail get-relational-database-master-user-password",
	"redshift get-cluster-credentials*", "redshift-serverless get-credentials",
	"gamelift get-instance-access",
	"connect get-federation-token",
	"appsync list-api-keys",
}

// awsSecretWith are reads that hand out a secret only with an option: the SSM parameter
// decrypted, the API Gateway key's value. glue get-connection gives the password unless
// told to hide it (awsSecretWithout).
var awsSecretWith = map[string]string{
	"ssm get-parameter":          "--with-decryption",
	"ssm get-parameters":         "--with-decryption",
	"ssm get-parameters-by-path": "--with-decryption",
	"ssm get-parameter-history":  "--with-decryption",
	"apigateway get-api-key":     "--include-value",
	"apigateway get-api-keys":    "--include-values",
}

var awsSecretWithout = map[string]string{
	"glue get-connection":  "--hide-password",
	"glue get-connections": "--hide-password",
}

// awsOperation finds an aws command's service and operation past the global options. ok
// is false when an option before them is not one the guard knows, or when either is only
// known when the command runs: then what it does is unknown.
func awsOperation(args []string) (service, operation string, ok bool) {
	var operands []string
	for i := 0; i < len(args) && len(operands) < 2; i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			if unknownWord(a) {
				return "", "", false
			}
			operands = append(operands, a)
			continue
		}
		name, _, hasValue := strings.Cut(a, "=")
		switch {
		case slices.Contains(awsGlobalValued, name):
			if !hasValue {
				i++ // its value
			}
		case slices.Contains(awsGlobalFlags, name) && !hasValue:
		default:
			return "", "", false
		}
	}
	operands = append(operands, "", "")
	return operands[0], operands[1], true
}

// awsReadOnly says whether an aws command only reads and hands out no secret.
func awsReadOnly(args []string) bool {
	service, op, ok := awsOperation(args)
	if !ok {
		return false
	}
	switch {
	case service == "":
		return hasFlag(args, "--version") // aws alone: nothing known to let through
	case service == "help" || op == "help":
		return true // aws help, aws ec2 help
	case op == "":
		return false // aws ec2: only its usage, but nothing to gain from letting it through
	case op == "wait":
		return true // waits until a state is reached, changing nothing
	}
	key := service + " " + op
	for _, s := range awsSecretReads {
		if key == s || (strings.HasSuffix(s, "*") && strings.HasPrefix(key, strings.TrimSuffix(s, "*"))) {
			return false
		}
	}
	if flag := awsSecretWith[key]; flag != "" && hasFlag(args, flag) {
		return false
	}
	if flag, ok := awsSecretWithout[key]; ok && !hasFlag(args, flag) {
		return false
	}
	switch service {
	case "s3":
		return op == "ls" // cp, sync, mv, rm, mb, rb, presign: not reads
	case "logs":
		if op == "tail" || op == "filter-log-events" {
			return true
		}
	case "cloudformation":
		if op == "validate-template" {
			return true
		}
	}
	for _, prefix := range []string{"describe-", "list-", "get-"} {
		if strings.HasPrefix(op, prefix) {
			return true
		}
	}
	return false
}

// hasFlag says whether a boolean option is given (--flag or --flag=value).
func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag || strings.HasPrefix(a, flag+"=") {
			return true
		}
	}
	return false
}
