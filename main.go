package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
)

const version = "1.0.0"

const prefix = "/cred"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: cred <customer>")
		os.Exit(1)
	}

	if os.Args[1] == "--version" || os.Args[1] == "-v" {
		fmt.Printf("cred %s\n", version)
		return
	}

	if err := checkAWSCLI(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := checkAWSCredentials(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	customer := os.Args[1]
	if !validName(customer) {
		fmt.Fprintln(os.Stderr, "Invalid customer name. Use only letters, digits, '_', '.', or '-'.")
		os.Exit(1)
	}
	runSession(customer)
}

// checkAWSCLI verifies the AWS CLI is installed.
func checkAWSCLI() error {
	cmd := exec.Command("aws", "--version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("AWS CLI not found. Please install it first.\n%s", string(out))
	}
	return nil
}

// checkAWSCredentials verifies AWS credentials are configured.
func checkAWSCredentials() error {
	cmd := exec.Command("aws", "sts", "get-caller-identity")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("AWS credentials not configured. Run 'aws configure' first.\n%s", string(out))
	}
	return nil
}

// runSession starts the interactive REPL for the given customer.
func runSession(customer string) {
	scanner := bufio.NewScanner(os.Stdin)
	env := ""

	for {
		printPrompt(customer, env)

		if !scanner.Scan() {
			fmt.Println()
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		args := splitArgs(line)
		command := args[0]

		switch command {
		case "exit":
			if env != "" {
				env = ""
			} else {
				return
			}

		case "create":
			if len(args) < 2 {
				fmt.Println("Usage: create <environment>")
				continue
			}
			if env != "" {
				fmt.Println("Already inside an environment. Type 'exit' to go back first.")
				continue
			}
			envName := args[1]
			if !validName(envName) {
				fmt.Println("Invalid environment name. Use only letters, digits, '_', '.', or '-'.")
				continue
			}
			err := createEnv(customer, envName)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error creating environment: %v\n", err)
				continue
			}
			fmt.Printf("Environment '%s' created.\n", envName)
			env = envName

		case "use":
			if len(args) < 2 {
				fmt.Println("Usage: use <environment>")
				continue
			}
			if env != "" {
				fmt.Println("Already inside an environment. Type 'exit' to go back first.")
				continue
			}
			envName := args[1]
			if !validName(envName) {
				fmt.Println("Invalid environment name. Use only letters, digits, '_', '.', or '-'.")
				continue
			}
			if !envExists(customer, envName) {
				fmt.Printf("Environment '%s' does not exist. Use 'create %s' to create it.\n", envName, envName)
				continue
			}
			env = envName

		case "store":
			if env == "" {
				fmt.Println("Enter an environment first. Use 'create <env>' or 'use <env>'.")
				continue
			}
			if len(args) < 2 {
				fmt.Println("Usage: store key=value,key=value,...")
				continue
			}
			raw := strings.Join(args[1:], " ")
			pairs, invalid := parsePairs(raw)
			if len(invalid) > 0 {
				fmt.Printf("Invalid key names (use letters, digits, '_', '.', '-'): %s\n", strings.Join(invalid, ", "))
			}
			if len(pairs) == 0 {
				fmt.Println("No valid key=value pairs found.")
				continue
			}
			storeParams(customer, env, pairs)

		case "get":
			if env == "" {
				fmt.Println("Enter an environment first. Use 'create <env>' or 'use <env>'.")
				continue
			}
			if len(args) < 2 {
				fmt.Println("Usage: get <key>")
				continue
			}
			key := args[1]
			if !validName(key) {
				fmt.Println("Invalid key name. Use only letters, digits, '_', '.', or '-'.")
				continue
			}
			val, err := getParam(customer, env, key)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				continue
			}
			fmt.Println(val)

		case "list":
			if env == "" {
				fmt.Println("Enter an environment first. Use 'create <env>' or 'use <env>'.")
				continue
			}
			keys, err := listParams(customer, env)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				continue
			}
			if len(keys) == 0 {
				fmt.Println("No keys found.")
			} else {
				for _, k := range keys {
					fmt.Println(k)
				}
			}

		case "delete":
			if env == "" {
				fmt.Println("Enter an environment first. Use 'create <env>' or 'use <env>'.")
				continue
			}
			if len(args) < 2 {
				fmt.Println("Usage: delete <key>")
				continue
			}
			key := args[1]
			if !validName(key) {
				fmt.Println("Invalid key name. Use only letters, digits, '_', '.', or '-'.")
				continue
			}
			err := deleteParam(customer, env, key)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				continue
			}
			fmt.Printf("Deleted '%s'.\n", key)

		case "envs":
			envs, err := listEnvs(customer)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				continue
			}
			if len(envs) == 0 {
				fmt.Println("No environments found.")
			} else {
				for _, e := range envs {
					fmt.Println(e)
				}
			}

		case "help":
			printHelp()

		default:
			fmt.Printf("Unknown command: %s. Type 'help' for available commands.\n", command)
		}
	}
}

// printPrompt prints the current prompt based on customer and environment.
func printPrompt(customer, env string) {
	if env == "" {
		fmt.Printf("%s> ", customer)
	} else {
		fmt.Printf("%s>%s> ", customer, env)
	}
}

// splitArgs splits a line into whitespace-separated arguments.
func splitArgs(line string) []string {
	return strings.Fields(line)
}

// parsePairs parses "key=value,key=value,..." into a map.
// Returns valid pairs and a list of invalid key names.
func parsePairs(raw string) (map[string]string, []string) {
	result := make(map[string]string)
	var invalid []string
	parts := strings.Split(raw, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		idx := strings.Index(part, "=")
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(part[:idx])
		val := strings.TrimSpace(part[idx+1:])
		if key == "" || val == "" {
			continue
		}
		if !validName(key) {
			invalid = append(invalid, key)
			continue
		}
		result[key] = val
	}
	return result, invalid
}

// validName checks that a name is safe for use in SSM paths.
var validNameRe = regexp.MustCompile(`^[a-zA-Z0-9_.\-]+$`)

func validName(name string) bool {
	return validNameRe.MatchString(name)
}

// paramPath builds the full Parameter Store path for a key.
func paramPath(customer, env, key string) string {
	return fmt.Sprintf("%s/%s/%s/%s", prefix, customer, env, key)
}

// envMarkerPath returns the path used to mark an environment as created.
func envMarkerPath(customer, env string) string {
	return fmt.Sprintf("%s/%s/%s/.env", prefix, customer, env)
}

// envExists checks whether an environment marker parameter exists.
func envExists(customer, env string) bool {
	path := envMarkerPath(customer, env)
	cmd := exec.Command("aws", "ssm", "get-parameter",
		"--name", path,
		"--output", "json",
	)
	err := cmd.Run()
	return err == nil
}

// createEnv creates a marker parameter to represent the environment.
func createEnv(customer, env string) error {
	path := envMarkerPath(customer, env)
	cmd := exec.Command("aws", "ssm", "put-parameter",
		"--name", path,
		"--value", "created",
		"--type", "String",
		"--overwrite",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return nil
}

// storeParams stores multiple key=value pairs as SecureString parameters.
func storeParams(customer, env string, pairs map[string]string) {
	for key, val := range pairs {
		path := paramPath(customer, env, key)
		cmd := exec.Command("aws", "ssm", "put-parameter",
			"--name", path,
			"--value", val,
			"--type", "SecureString",
			"--overwrite",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to store '%s': %s\n", key, strings.TrimSpace(string(out)))
			continue
		}
		fmt.Printf("Stored '%s'.\n", key)
	}
}

// getParam retrieves and decrypts a single parameter value.
func getParam(customer, env, key string) (string, error) {
	path := paramPath(customer, env, key)
	cmd := exec.Command("aws", "ssm", "get-parameter",
		"--name", path,
		"--with-decryption",
		"--output", "json",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("key '%s' not found", key)
	}

	var resp struct {
		Parameter struct {
			Value string `json:"Value"`
		} `json:"Parameter"`
	}
	if err := json.Unmarshal(out, &resp); err != nil {
		return "", fmt.Errorf("failed to parse response: %v", err)
	}
	return resp.Parameter.Value, nil
}

// ssmPathPrefix returns the Parameter Store path prefix for an environment.
func ssmPathPrefix(customer, env string) string {
	return fmt.Sprintf("%s/%s/%s/", prefix, customer, env)
}

// listParams lists all parameter keys under a customer/environment path.
func listParams(customer, env string) ([]string, error) {
	pathPfx := ssmPathPrefix(customer, env)

	var keys []string
	nextToken := ""

	for {
		args := []string{"ssm", "get-parameters-by-path",
			"--path", pathPfx,
			"--output", "json",
		}
		if nextToken != "" {
			args = append(args, "--next-token", nextToken)
		}

		cmd := exec.Command("aws", args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("%s", strings.TrimSpace(string(out)))
		}

		var resp struct {
			Parameters []struct {
				Name string `json:"Name"`
			} `json:"Parameters"`
			NextToken string `json:"NextToken"`
		}
		if err := json.Unmarshal(out, &resp); err != nil {
			return nil, fmt.Errorf("failed to parse response: %v", err)
		}

		for _, p := range resp.Parameters {
			short := strings.TrimPrefix(p.Name, pathPfx)
			if short == ".env" {
				continue
			}
			keys = append(keys, short)
		}

		if resp.NextToken == "" {
			break
		}
		nextToken = resp.NextToken
	}

	sort.Strings(keys)
	return keys, nil
}

// listEnvs lists all environments for a customer by looking at marker parameters.
func listEnvs(customer string) ([]string, error) {
	pathPfx := fmt.Sprintf("%s/%s/", prefix, customer)
	nextToken := ""
	seen := make(map[string]bool)

	for {
		args := []string{"ssm", "get-parameters-by-path",
			"--path", pathPfx,
			"--recursive",
			"--output", "json",
		}
		if nextToken != "" {
			args = append(args, "--next-token", nextToken)
		}

		cmd := exec.Command("aws", args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("%s", strings.TrimSpace(string(out)))
		}

		var resp struct {
			Parameters []struct {
				Name string `json:"Name"`
			} `json:"Parameters"`
			NextToken string `json:"NextToken"`
		}
		if err := json.Unmarshal(out, &resp); err != nil {
			return nil, fmt.Errorf("failed to parse response: %v", err)
		}

		for _, p := range resp.Parameters {
			rest := strings.TrimPrefix(p.Name, pathPfx)
			parts := strings.SplitN(rest, "/", 2)
			if len(parts) >= 1 && parts[0] != "" {
				seen[parts[0]] = true
			}
		}

		if resp.NextToken == "" {
			break
		}
		nextToken = resp.NextToken
	}

	var envs []string
	for e := range seen {
		envs = append(envs, e)
	}
	sort.Strings(envs)
	return envs, nil
}

// deleteParam removes a parameter from Parameter Store.
func deleteParam(customer, env, key string) error {
	path := paramPath(customer, env, key)
	cmd := exec.Command("aws", "ssm", "delete-parameter",
		"--name", path,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return nil
}

// printHelp displays available commands.
func printHelp() {
	help := `
Commands:
  create <env>                  Create an environment and enter it
  use <env>                     Enter an existing environment
  store key=val,key=val,...     Store secrets (SecureString) in current environment
  get <key>                     Retrieve a decrypted secret
  list                          List all keys in current environment
  delete <key>                  Delete a key from current environment
  envs                          List all environments for this customer
  exit                          Exit environment (or quit if at top level)
  help                          Show this help`
	fmt.Println(help)
}
