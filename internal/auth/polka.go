package auth

import (
	"fmt"
	"net/http"
	"strings"
)

func GetAPIKey(headers http.Header) (string, error) {
	authStr := headers.Get("Authorization")
	if authStr == "" {
		return "", fmt.Errorf("no valid API key")
	}

	authStr = strings.TrimPrefix(authStr, "ApiKey ")
	return authStr, nil
}
