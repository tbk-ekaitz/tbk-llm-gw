package storage

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/tbk-ekaitz/tbk-llm-gw/internal/models"
)

// Storage manages accounts and API keys
type Storage struct {
	mu       sync.RWMutex
	accounts map[string]*models.Account // keyed by network base IP
	apiKeys  map[string]string          // API key -> network base IP (for quick lookup)
	dataDir  string
	filePath string
}

// accountPersist is used for JSON persistence (includes PasswordHash)
type accountPersist struct {
	ID             string          `json:"id"`
	IPNetwork      string          `json:"ip_network"`
	PasswordHash   string          `json:"password_hash"` // Included for persistence
	PermanentKey   *models.APIKey  `json:"permanent_key"`
	VolatileKeys   []models.APIKey `json:"volatile_keys"`
	TotalSpent     float64         `json:"total_spent"`
	CreatedAt      time.Time       `json:"created_at"`
	LastAccessedAt time.Time       `json:"last_accessed_at"`
}

// New creates a new storage instance
func New(dataDir string) (*Storage, error) {
	s := &Storage{
		accounts: make(map[string]*models.Account),
		apiKeys:  make(map[string]string),
		dataDir:  dataDir,
		filePath: filepath.Join(dataDir, "accounts.json"),
	}

	// Create data directory if it doesn't exist
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	// Load existing data
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to load data: %w", err)
	}

	return s, nil
}

// Reload synchronizes storage with disk (useful before auth operations)
func (s *Storage) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.reloadFromDisk()
}

// GetAccount retrieves an account by network base IP
func (s *Storage) GetAccount(networkBase string) *models.Account {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.accounts[networkBase]
}

// GetAccountByAPIKey retrieves an account by API key
func (s *Storage) GetAccountByAPIKey(apiKey string) *models.Account {
	s.mu.RLock()
	defer s.mu.RUnlock()

	networkBase, ok := s.apiKeys[apiKey]
	if !ok {
		return nil
	}
	return s.accounts[networkBase]
}

// CreateAccount creates a new account for a network
func (s *Storage) CreateAccount(networkBase, passwordHash string) (*models.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.accounts[networkBase]; exists {
		return nil, fmt.Errorf("account already exists for network: %s", networkBase)
	}

	account := &models.Account{
		ID:             generateID(),
		IPNetwork:      networkBase,
		PasswordHash:   passwordHash,
		VolatileKeys:   []models.APIKey{},
		CreatedAt:      time.Now(),
		LastAccessedAt: time.Now(),
	}

	s.accounts[networkBase] = account

	if err := s.save(); err != nil {
		delete(s.accounts, networkBase)
		return nil, err
	}

	return account, nil
}

// SetPermanentKey sets or replaces the permanent API key for an account
func (s *Storage) SetPermanentKey(networkBase string, key models.APIKey) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	account, ok := s.accounts[networkBase]
	if !ok {
		return fmt.Errorf("account not found: %s", networkBase)
	}

	// Remove old permanent key from index if exists
	if account.PermanentKey != nil {
		delete(s.apiKeys, account.PermanentKey.Key)
	}

	key.IsVolatile = false
	account.PermanentKey = &key
	account.LastAccessedAt = time.Now()
	s.apiKeys[key.Key] = networkBase

	return s.save()
}

// AddVolatileKey adds a new volatile API key to an account
func (s *Storage) AddVolatileKey(networkBase string, key models.APIKey) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	account, ok := s.accounts[networkBase]
	if !ok {
		return fmt.Errorf("account not found: %s", networkBase)
	}

	key.IsVolatile = true
	account.VolatileKeys = append(account.VolatileKeys, key)
	account.LastAccessedAt = time.Now()
	s.apiKeys[key.Key] = networkBase

	// Volatile keys are NOT persisted to disk
	return nil
}

// UpdateUsage updates usage statistics for an API key
func (s *Storage) UpdateUsage(apiKey string, tokensIn, tokensOut int64, cost float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	networkBase, ok := s.apiKeys[apiKey]
	if !ok {
		return fmt.Errorf("API key not found")
	}

	account := s.accounts[networkBase]
	account.TotalSpent += cost
	account.LastAccessedAt = time.Now()

	// Update specific key usage
	if account.PermanentKey != nil && account.PermanentKey.Key == apiKey {
		account.PermanentKey.Usage.RequestCount++
		account.PermanentKey.Usage.TokensIn += tokensIn
		account.PermanentKey.Usage.TokensOut += tokensOut
		account.PermanentKey.Usage.TotalCost += cost
		account.PermanentKey.LastUsed = time.Now()
	} else {
		for i := range account.VolatileKeys {
			if account.VolatileKeys[i].Key == apiKey {
				account.VolatileKeys[i].Usage.RequestCount++
				account.VolatileKeys[i].Usage.TokensIn += tokensIn
				account.VolatileKeys[i].Usage.TokensOut += tokensOut
				account.VolatileKeys[i].Usage.TotalCost += cost
				account.VolatileKeys[i].LastUsed = time.Now()
				break
			}
		}
	}

	return s.save()
}

// DeleteAccount removes an account and all its keys
func (s *Storage) DeleteAccount(networkBase string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Reload to sync with external changes
	if err := s.reloadFromDisk(); err != nil {
		return fmt.Errorf("failed to sync before delete: %w", err)
	}

	account, ok := s.accounts[networkBase]
	if !ok {
		return fmt.Errorf("account not found: %s", networkBase)
	}

	// Remove all API keys from index
	if account.PermanentKey != nil {
		delete(s.apiKeys, account.PermanentKey.Key)
	}
	for _, key := range account.VolatileKeys {
		delete(s.apiKeys, key.Key)
	}

	delete(s.accounts, networkBase)
	return s.save()
}

// ListAccounts returns all accounts (for admin purposes)
func (s *Storage) ListAccounts() []*models.Account {
	s.mu.RLock()
	defer s.mu.RUnlock()

	accounts := make([]*models.Account, 0, len(s.accounts))
	for _, acc := range s.accounts {
		accounts = append(accounts, acc)
	}
	return accounts
}

// RevokeAPIKey revokes a specific API key
func (s *Storage) RevokeAPIKey(apiKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Reload to sync with external changes
	if err := s.reloadFromDisk(); err != nil {
		return fmt.Errorf("failed to sync before revoke: %w", err)
	}

	networkBase, ok := s.apiKeys[apiKey]
	if !ok {
		return fmt.Errorf("API key not found")
	}

	account := s.accounts[networkBase]

	// Check if it's the permanent key
	if account.PermanentKey != nil && account.PermanentKey.Key == apiKey {
		account.PermanentKey = nil
	} else {
		// Remove from volatile keys
		for i, key := range account.VolatileKeys {
			if key.Key == apiKey {
				account.VolatileKeys = append(account.VolatileKeys[:i], account.VolatileKeys[i+1:]...)
				break
			}
		}
	}

	delete(s.apiKeys, apiKey)
	return s.save()
}

// Internal methods

func (s *Storage) load() error {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}

	var persistAccounts []*accountPersist
	if err := json.Unmarshal(data, &persistAccounts); err != nil {
		return fmt.Errorf("failed to parse accounts file: %w", err)
	}

	for _, persist := range persistAccounts {
		// Convert from persistence format to runtime format
		acc := &models.Account{
			ID:             persist.ID,
			IPNetwork:      persist.IPNetwork,
			PasswordHash:   persist.PasswordHash, // Restored from disk
			PermanentKey:   persist.PermanentKey,
			TotalSpent:     persist.TotalSpent,
			CreatedAt:      persist.CreatedAt,
			LastAccessedAt: persist.LastAccessedAt,
			VolatileKeys:   []models.APIKey{}, // Always start empty (not persisted)
		}

		s.accounts[acc.IPNetwork] = acc
		// Only index permanent keys (volatile keys are not persisted)
		if acc.PermanentKey != nil {
			s.apiKeys[acc.PermanentKey.Key] = acc.IPNetwork
		}
	}

	return nil
}

// reloadFromDisk reloads persistent data from disk while preserving volatile keys
// This ensures synchronization when external processes (admin CLI) modify the file
func (s *Storage) reloadFromDisk() error {
	// Backup volatile keys (they're in-memory only)
	volatileBackup := make(map[string][]models.APIKey)
	for network, acc := range s.accounts {
		if len(acc.VolatileKeys) > 0 {
			volatileBackup[network] = acc.VolatileKeys
		}
	}

	// Clear and reload
	s.accounts = make(map[string]*models.Account)
	s.apiKeys = make(map[string]string)

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // Fresh start
		}
		return fmt.Errorf("failed to reload accounts: %w", err)
	}

	var persistAccounts []*accountPersist
	if err := json.Unmarshal(data, &persistAccounts); err != nil {
		return fmt.Errorf("failed to parse accounts file: %w", err)
	}

	for _, persist := range persistAccounts {
		// Convert from persistence format to runtime format
		acc := &models.Account{
			ID:             persist.ID,
			IPNetwork:      persist.IPNetwork,
			PasswordHash:   persist.PasswordHash, // Restored from disk
			PermanentKey:   persist.PermanentKey,
			TotalSpent:     persist.TotalSpent,
			CreatedAt:      persist.CreatedAt,
			LastAccessedAt: persist.LastAccessedAt,
			VolatileKeys:   []models.APIKey{}, // Always start empty
		}

		s.accounts[acc.IPNetwork] = acc
		if acc.PermanentKey != nil {
			s.apiKeys[acc.PermanentKey.Key] = acc.IPNetwork
		}

		// Restore volatile keys for this account
		if vKeys, exists := volatileBackup[acc.IPNetwork]; exists {
			acc.VolatileKeys = vKeys
			for _, vKey := range vKeys {
				s.apiKeys[vKey.Key] = acc.IPNetwork
			}
		}
	}

	return nil
}

func (s *Storage) save() error {
	// Convert to persistence format (includes PasswordHash, excludes volatile keys)
	persistAccounts := make([]*accountPersist, 0, len(s.accounts))
	for _, acc := range s.accounts {
		persist := &accountPersist{
			ID:             acc.ID,
			IPNetwork:      acc.IPNetwork,
			PasswordHash:   acc.PasswordHash, // Now persisted
			PermanentKey:   acc.PermanentKey,
			VolatileKeys:   nil, // Never persist volatile keys
			TotalSpent:     acc.TotalSpent,
			CreatedAt:      acc.CreatedAt,
			LastAccessedAt: acc.LastAccessedAt,
		}
		persistAccounts = append(persistAccounts, persist)
	}

	data, err := json.MarshalIndent(persistAccounts, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal accounts: %w", err)
	}

	// Write atomically using temp file
	tmpPath := s.filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write accounts file: %w", err)
	}

	if err := os.Rename(tmpPath, s.filePath); err != nil {
		return fmt.Errorf("failed to rename accounts file: %w", err)
	}

	return nil
}

func generateID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp-based ID if random generation fails
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return fmt.Sprintf("%x", b)
}
