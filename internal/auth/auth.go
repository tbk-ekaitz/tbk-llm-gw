package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

const (
	bcryptCost    = 12
	apiKeyLength  = 32 // 32 bytes = 64 hex chars
	apiKeyPrefix  = "tbk-"
)

// HashPassword creates a bcrypt hash of the password
func HashPassword(password string) (string, error) {
	if len(password) < 8 {
		return "", fmt.Errorf("password must be at least 8 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(hash), nil
}

// VerifyPassword checks if the password matches the hash
func VerifyPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateAPIKey creates a new random API key
func GenerateAPIKey() (string, error) {
	bytes := make([]byte, apiKeyLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate API key: %w", err)
	}
	return apiKeyPrefix + hex.EncodeToString(bytes), nil
}

// GetNetworkBase extracts the /24 network base from an IP address
// e.g., "192.168.1.105" -> "192.168.1.0"
func GetNetworkBase(ipStr string) (string, error) {
	// Handle IPv6-mapped IPv4 addresses
	if strings.HasPrefix(ipStr, "::ffff:") {
		ipStr = strings.TrimPrefix(ipStr, "::ffff:")
	}

	// Handle port in address
	if strings.Contains(ipStr, ":") && !strings.Contains(ipStr, "::") {
		host, _, err := net.SplitHostPort(ipStr)
		if err == nil {
			ipStr = host
		}
	}

	ip := net.ParseIP(ipStr)
	if ip == nil {
		return "", fmt.Errorf("invalid IP address: %s", ipStr)
	}

	// Convert to IPv4 if possible
	ip4 := ip.To4()
	if ip4 == nil {
		return "", fmt.Errorf("IPv6 not supported, only IPv4: %s", ipStr)
	}

	// Apply /24 mask (255.255.255.0)
	// Or just indiv, for the better
	mask := net.CIDRMask(32, 32)
	network := ip4.Mask(mask)

	return network.String(), nil
}

// IsIPInNetwork checks if an IP belongs to the allowed network
func IsIPInNetwork(ipStr, networkCIDR string) (bool, error) {
	// Handle IPv6-mapped IPv4 addresses
	if strings.HasPrefix(ipStr, "::ffff:") {
		ipStr = strings.TrimPrefix(ipStr, "::ffff:")
	}

	// Handle port in address
	if strings.Contains(ipStr, ":") && !strings.Contains(ipStr, "::") {
		host, _, err := net.SplitHostPort(ipStr)
		if err == nil {
			ipStr = host
		}
	}

	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false, fmt.Errorf("invalid IP address: %s", ipStr)
	}

	_, network, err := net.ParseCIDR(networkCIDR)
	if err != nil {
		return false, fmt.Errorf("invalid network CIDR: %s", networkCIDR)
	}

	return network.Contains(ip), nil
}
