package database

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/encryption"
)

// User represents a user entity for encryption purposes
type User struct {
	ID               string
	Email            string
	EncryptedEmail   *encryption.EncryptedField
	Phone            *string
	EncryptedPhone   *encryption.EncryptedField
	Address          *string
	EncryptedAddress *encryption.EncryptedField
	Metadata         map[string]interface{}
}

// VPNInterface represents a VPN interface entity for encryption purposes
type VPNInterface struct {
	ID                   string
	PrivateKey           string
	EncryptedKey         *encryption.EncryptedField
	PreSharedKey         string
	EncryptedPSK         *encryption.EncryptedField
	Config               string
	EncryptedConfig      *encryption.EncryptedField
	Metadata             map[string]interface{}
}

// EncryptedString represents an encrypted string field in the database
type EncryptedString struct {
	*encryption.EncryptedField
	fe *encryption.FieldEncryption
}

// NewEncryptedString creates a new encrypted string with the given field encryption
func NewEncryptedString(fe *encryption.FieldEncryption) *EncryptedString {
	return &EncryptedString{
		EncryptedField: &encryption.EncryptedField{},
		fe:             fe,
	}
}

// SetPlaintext encrypts and stores the plaintext value
func (es *EncryptedString) SetPlaintext(plaintext string) error {
	if es.fe == nil {
		return fmt.Errorf("field encryption not initialized")
	}

	encrypted, err := es.fe.Encrypt(plaintext)
	if err != nil {
		return fmt.Errorf("failed to encrypt plaintext: %w", err)
	}

	es.EncryptedField = encrypted
	return nil
}

// GetPlaintext decrypts and returns the plaintext value
func (es *EncryptedString) GetPlaintext() (string, error) {
	if es.fe == nil {
		return "", fmt.Errorf("field encryption not initialized")
	}

	if es.EncryptedField == nil {
		return "", nil
	}

	return es.fe.Decrypt(es.EncryptedField)
}

// Value implements the driver.Valuer interface for database storage
func (es *EncryptedString) Value() (driver.Value, error) {
	if es.EncryptedField == nil {
		return nil, nil
	}

	return json.Marshal(es.EncryptedField)
}

// Scan implements the sql.Scanner interface for database retrieval
func (es *EncryptedString) Scan(value interface{}) error {
	if value == nil {
		es.EncryptedField = &encryption.EncryptedField{}
		return nil
	}

	var jsonData []byte
	switch v := value.(type) {
	case []byte:
		jsonData = v
	case string:
		jsonData = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into EncryptedString", value)
	}

	var field encryption.EncryptedField
	if err := json.Unmarshal(jsonData, &field); err != nil {
		return fmt.Errorf("failed to unmarshal encrypted field: %w", err)
	}

	es.EncryptedField = &field
	return nil
}

// EncryptedRepository provides encrypted field support for repositories
type EncryptedRepository struct {
	fe *encryption.FieldEncryption
}

// NewEncryptedRepository creates a new encrypted repository with field encryption
func NewEncryptedRepository(fe *encryption.FieldEncryption) *EncryptedRepository {
	return &EncryptedRepository{
		fe: fe,
	}
}

// EncryptField encrypts a single field value
func (er *EncryptedRepository) EncryptField(ctx context.Context, plaintext string) (*encryption.EncryptedField, error) {
	return er.fe.Encrypt(plaintext)
}

// DecryptField decrypts a single field value
func (er *EncryptedRepository) DecryptField(ctx context.Context, field *encryption.EncryptedField) (string, error) {
	return er.fe.Decrypt(field)
}

// EncryptFields encrypts multiple fields
func (er *EncryptedRepository) EncryptFields(ctx context.Context, fields map[string]string) (map[string]*encryption.EncryptedField, error) {
	return er.fe.EncryptSensitiveFields(fields)
}

// DecryptFields decrypts multiple fields
func (er *EncryptedRepository) DecryptFields(ctx context.Context, fields map[string]*encryption.EncryptedField) (map[string]string, error) {
	return er.fe.DecryptSensitiveFields(fields)
}

// UserEncryptedRepository handles encrypted user data
type UserEncryptedRepository struct {
	*EncryptedRepository
}

// NewUserEncryptedRepository creates a new user encrypted repository
func NewUserEncryptedRepository(fe *encryption.FieldEncryption) *UserEncryptedRepository {
	return &UserEncryptedRepository{
		EncryptedRepository: NewEncryptedRepository(fe),
	}
}

// EncryptUserSensitiveData encrypts user sensitive fields
func (uer *UserEncryptedRepository) EncryptUserSensitiveData(ctx context.Context, user *User) error {
	if user == nil {
		return fmt.Errorf("user cannot be nil")
	}

	// Encrypt email if present
	if user.Email != "" {
		encrypted, err := uer.EncryptField(ctx, user.Email)
		if err != nil {
			return fmt.Errorf("failed to encrypt user email: %w", err)
		}
		user.EncryptedEmail = encrypted
		user.Email = "" // Clear plaintext
	}

	// Encrypt phone if present
	if user.Phone != nil && *user.Phone != "" {
		encrypted, err := uer.EncryptField(ctx, *user.Phone)
		if err != nil {
			return fmt.Errorf("failed to encrypt user phone: %w", err)
		}
		user.EncryptedPhone = encrypted
		user.Phone = nil // Clear plaintext
	}

	// Encrypt address if present
	if user.Address != nil && *user.Address != "" {
		encrypted, err := uer.EncryptField(ctx, *user.Address)
		if err != nil {
			return fmt.Errorf("failed to encrypt user address: %w", err)
		}
		user.EncryptedAddress = encrypted
		user.Address = nil // Clear plaintext
	}

	return nil
}

// DecryptUserSensitiveData decrypts user sensitive fields
func (uer *UserEncryptedRepository) DecryptUserSensitiveData(ctx context.Context, user *User) error {
	if user == nil {
		return fmt.Errorf("user cannot be nil")
	}

	// Decrypt email if present
	if user.EncryptedEmail != nil {
		email, err := uer.DecryptField(ctx, user.EncryptedEmail)
		if err != nil {
			return fmt.Errorf("failed to decrypt user email: %w", err)
		}
		user.Email = email
	}

	// Decrypt phone if present
	if user.EncryptedPhone != nil {
		phone, err := uer.DecryptField(ctx, user.EncryptedPhone)
		if err != nil {
			return fmt.Errorf("failed to decrypt user phone: %w", err)
		}
		user.Phone = &phone
	}

	// Decrypt address if present
	if user.EncryptedAddress != nil {
		address, err := uer.DecryptField(ctx, user.EncryptedAddress)
		if err != nil {
			return fmt.Errorf("failed to decrypt user address: %w", err)
		}
		user.Address = &address
	}

	return nil
}

// VPNEncryptedRepository handles encrypted VPN configuration data
type VPNEncryptedRepository struct {
	*EncryptedRepository
}

// NewVPNEncryptedRepository creates a new VPN encrypted repository
func NewVPNEncryptedRepository(fe *encryption.FieldEncryption) *VPNEncryptedRepository {
	return &VPNEncryptedRepository{
		EncryptedRepository: NewEncryptedRepository(fe),
	}
}

// EncryptVPNSensitiveData encrypts VPN sensitive configuration fields
func (ver *VPNEncryptedRepository) EncryptVPNSensitiveData(ctx context.Context, config *VPNInterface) error {
	if config == nil {
		return fmt.Errorf("VPN config cannot be nil")
	}

	// Define sensitive fields that need encryption
	sensitiveFields := map[string]string{}

	if config.PrivateKey != "" {
		sensitiveFields["private_key"] = config.PrivateKey
	}
	if config.PreSharedKey != nil && *config.PreSharedKey != "" {
		sensitiveFields["pre_shared_key"] = *config.PreSharedKey
	}

	// Encrypt all sensitive fields
	if len(sensitiveFields) > 0 {
		encrypted, err := ver.EncryptFields(ctx, sensitiveFields)
		if err != nil {
			return fmt.Errorf("failed to encrypt VPN sensitive data: %w", err)
		}

		// Store encrypted fields
		if encPrivateKey, exists := encrypted["private_key"]; exists {
			config.EncryptedPrivateKey = encPrivateKey
			config.PrivateKey = "" // Clear plaintext
		}
		if encPreSharedKey, exists := encrypted["pre_shared_key"]; exists {
			config.EncryptedPreSharedKey = encPreSharedKey
			config.PreSharedKey = nil // Clear plaintext
		}
	}

	return nil
}

// DecryptVPNSensitiveData decrypts VPN sensitive configuration fields
func (ver *VPNEncryptedRepository) DecryptVPNSensitiveData(ctx context.Context, config *VPNInterface) error {
	if config == nil {
		return fmt.Errorf("VPN config cannot be nil")
	}

	// Decrypt private key if present
	if config.EncryptedPrivateKey != nil {
		privateKey, err := ver.DecryptField(ctx, config.EncryptedPrivateKey)
		if err != nil {
			return fmt.Errorf("failed to decrypt private key: %w", err)
		}
		config.PrivateKey = privateKey
	}

	// Decrypt pre-shared key if present
	if config.EncryptedPreSharedKey != nil {
		preSharedKey, err := ver.DecryptField(ctx, config.EncryptedPreSharedKey)
		if err != nil {
			return fmt.Errorf("failed to decrypt pre-shared key: %w", err)
		}
		config.PreSharedKey = &preSharedKey
	}

	return nil
}

// EncryptionService provides high-level encryption operations
type EncryptionService struct {
	keyManager *encryption.KeyManager
	fe         *encryption.FieldEncryption
}

// NewEncryptionService creates a new encryption service
func NewEncryptionService(keyPath string) (*EncryptionService, error) {
	keyManager := encryption.NewKeyManager(keyPath)

	// Try to load existing key, create new one if not found
	key, err := keyManager.LoadKey()
	if err != nil {
		// Generate new key if none exists
		key, err = keyManager.GenerateKey()
		if err != nil {
			return nil, fmt.Errorf("failed to generate encryption key: %w", err)
		}

		// Save the new key
		if err = keyManager.SaveKey(key); err != nil {
			return nil, fmt.Errorf("failed to save encryption key: %w", err)
		}
	}

	// Create field encryption instance
	fe, err := encryption.NewFieldEncryption(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create field encryption: %w", err)
	}

	return &EncryptionService{
		keyManager: keyManager,
		fe:         fe,
	}, nil
}

// GetFieldEncryption returns the field encryption instance
func (es *EncryptionService) GetFieldEncryption() *encryption.FieldEncryption {
	return es.fe
}

// RotateKey generates new encryption key and updates the service
func (es *EncryptionService) RotateKey() error {
	// Generate new key
	newKey, err := es.keyManager.GenerateKey()
	if err != nil {
		return fmt.Errorf("failed to generate new key: %w", err)
	}

	// Save new key
	if err = es.keyManager.SaveKey(newKey); err != nil {
		return fmt.Errorf("failed to save new key: %w", err)
	}

	// Create new field encryption instance
	newFe, err := encryption.NewFieldEncryption(newKey)
	if err != nil {
		return fmt.Errorf("failed to create new field encryption: %w", err)
	}

	es.fe = newFe
	return nil
}

// ValidateEncryption validates that encryption is working correctly
func (es *EncryptionService) ValidateEncryption() error {
	testData := fmt.Sprintf("validation_%d", time.Now().UnixNano())

	// Encrypt test data
	encrypted, err := es.fe.Encrypt(testData)
	if err != nil {
		return fmt.Errorf("encryption validation failed: %w", err)
	}

	// Decrypt test data
	decrypted, err := es.fe.Decrypt(encrypted)
	if err != nil {
		return fmt.Errorf("decryption validation failed: %w", err)
	}

	// Verify data integrity
	if decrypted != testData {
		return fmt.Errorf("encryption validation failed: data mismatch")
	}

	return nil
}
