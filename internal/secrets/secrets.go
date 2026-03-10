package secrets

import (
	"context"
	"fmt"
	"os"
	"strings"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
)

var gemEnvVars = []string{
	"GEM_API_KEY",
	"TALENT_MAPPING_GEM_API_KEY",
}

// GetGemAPIKey returns the Gem API key from env or Secret Manager.
// Env: GEM_API_KEY, TALENT_MAPPING_GEM_API_KEY.
// Secret Manager: tries {K_SERVICE}-gem-api-key, then talent-mapping-gem-api-key.
func GetGemAPIKey(ctx context.Context) (string, error) {
	for _, name := range gemEnvVars {
		if k := strings.TrimSpace(os.Getenv(name)); k != "" {
			return k, nil
		}
	}
	key, err := getSecretBySuffix(ctx, "gem-api-key")
	if err == nil {
		return strings.TrimSpace(key), nil
	}
	return "", err
}

// getSecretBySuffix tries Secret Manager with several possible secret names.
func getSecretBySuffix(ctx context.Context, suffix string) (string, error) {
	client, err := secretmanager.NewClient(ctx)
	if err != nil {
		return "", fmt.Errorf("Secret Manager client: %w", err)
	}
	defer client.Close()

	projectID := os.Getenv("PROJECT_ID")
	if projectID == "" {
		return "", fmt.Errorf("PROJECT_ID not set (run in Cloud Run or set GEM_API_KEY locally)")
	}

	tryNames := []string{}
	if sn := os.Getenv("K_SERVICE"); sn != "" {
		tryNames = append(tryNames, fmt.Sprintf("%s-%s", sn, suffix))
	}
	tryNames = append(tryNames,
		"talent-mapping-"+suffix,
		"talent-mapping-product-"+suffix,
	)

	seen := make(map[string]bool)
	var unique []string
	for _, n := range tryNames {
		if !seen[n] {
			seen[n] = true
			unique = append(unique, n)
		}
	}

	for _, fullSecretName := range unique {
		secretPath := fmt.Sprintf("projects/%s/secrets/%s/versions/latest", projectID, fullSecretName)
		result, err := client.AccessSecretVersion(ctx, &secretmanagerpb.AccessSecretVersionRequest{
			Name: secretPath,
		})
		if err == nil {
			return string(result.Payload.Data), nil
		}
	}
	return "", fmt.Errorf("gem API key not in env (GEM_API_KEY, TALENT_MAPPING_GEM_API_KEY) or Secret Manager. Create a secret in project %s with one of these names: %s", projectID, unique)
}
