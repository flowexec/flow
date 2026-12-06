package env

import (
	"errors"
	"fmt"
	"os"

	"github.com/flowexec/flow/v2/internal/redact"
	"github.com/flowexec/flow/v2/internal/vault"
	"github.com/flowexec/flow/v2/pkg/logger"
	"github.com/flowexec/flow/v2/types/executable"
)

func ResolveParameterValue(
	currentVault string,
	param executable.Parameter,
	promptedEnv map[string]string,
) (string, error) {
	if val, found := promptedEnv[param.EnvKey]; found {
		// existing values win - these could come in as a param override from the CLI
		return val, nil
	}

	switch {
	case param.Text == "" && param.SecretRef == "" && param.Prompt == "":
		return "", nil
	case param.Text != "":
		return param.Text, nil
	case param.Prompt != "":
		val, ok := promptedEnv[param.EnvKey]
		if !ok {
			return "", errors.New("failed to get value for parameter")
		}
		return val, nil
	case param.SecretRef != "":
		val, err := resolveSecretValue(currentVault, param.SecretRef)
		if err != nil {
			return "", fmt.Errorf("parameter %q: %w", param.EnvKey, err)
		}
		return val, nil
	case param.OutputFile != "":
		return "", errors.New("outputFile parameter value should be resolved using ResolveParameterFileValue")
	default:
		return "", errors.New("failed to get value for parameter")
	}
}

func resolveSecretValue(
	currentVault string,
	secretRef string,
) (string, error) {
	rVault, key, err := vault.RefToParts(vault.SecretRef(secretRef))
	if err != nil {
		return "", err
	}
	if rVault == "" {
		rVault = currentVault
	}
	cfg, v, err := vault.VaultFromName(rVault)
	if err != nil {
		return "", err
	}
	defer v.Close()
	registerVaultKeys(cfg)
	secret, err := v.GetSecret(key)
	if err != nil {
		return "", fmt.Errorf("secret %q in vault %q: %w", key, rVault, err)
	}
	value := secret.PlainTextString()
	if !redact.Add(secretRef, value) {
		logger.Log().Warnf("secret %q is shorter than %d characters and will not be masked in output",
			secretRef, redact.MinLength)
	}
	return value, nil
}

// registerVaultKeys masks a vault's encryption key or identity when it is read from an env var
// (and so reachable by the executable). Keys read from files are left to the vault module.
func registerVaultKeys(cfg *vault.VaultConfig) {
	if cfg == nil {
		return
	}
	var envNames []string
	if cfg.Aes != nil {
		for _, src := range cfg.Aes.KeySource {
			if src.Type == "env" {
				envNames = append(envNames, src.Name)
			}
		}
	}
	if cfg.Age != nil {
		for _, src := range cfg.Age.IdentitySources {
			if src.Type == "env" {
				envNames = append(envNames, src.Name)
			}
		}
	}
	for _, name := range envNames {
		if val := os.Getenv(name); val != "" {
			redact.Add(name, val)
		}
	}
}
