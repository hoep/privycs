package entities

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestNewUserTheme(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		wantErr bool
	}{
		{
			name:    "creates user theme with valid user ID",
			userID:  "user-123",
			wantErr: false,
		},
		{
			name:    "creates user theme with UUID user ID",
			userID:  "550e8400-e29b-41d4-a716-446655440000",
			wantErr: false,
		},
		{
			name:    "fails with empty user ID",
			userID:  "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userTheme, err := NewUserTheme(tt.userID)

			if tt.wantErr {
				if err == nil {
					t.Error("NewUserTheme() should return error for empty userID")
				}
				return
			}

			if err != nil {
				t.Errorf("NewUserTheme() unexpected error: %v", err)
				return
			}

			if userTheme.ID == "" {
				t.Error("UserTheme ID should not be empty")
			}
			if !strings.HasPrefix(string(userTheme.ID), "theme_") {
				t.Error("UserTheme ID should have 'theme_' prefix")
			}
			if userTheme.UserID != tt.userID {
				t.Errorf("UserTheme UserID = %v, want %v", userTheme.UserID, tt.userID)
			}
			if userTheme.CurrentMode != ThemeModeLight {
				t.Errorf("UserTheme CurrentMode = %v, want %v", userTheme.CurrentMode, ThemeModeLight)
			}
			if userTheme.Version != 1 {
				t.Errorf("UserTheme Version = %v, want %v", userTheme.Version, 1)
			}
			if userTheme.LightTheme.Name != "Privycs Light" {
				t.Errorf("Light theme name = %v, want 'Privycs Light'", userTheme.LightTheme.Name)
			}
			if userTheme.DarkTheme.Name != "Privycs Dark" {
				t.Errorf("Dark theme name = %v, want 'Privycs Dark'", userTheme.DarkTheme.Name)
			}
		})
	}
}

func TestUserThemeID_String(t *testing.T) {
	tests := []struct {
		name string
		id   UserThemeID
		want string
	}{
		{
			name: "returns string representation",
			id:   UserThemeID("test-theme-id-123"),
			want: "test-theme-id-123",
		},
		{
			name: "handles empty ID",
			id:   UserThemeID(""),
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(tt.id); got != tt.want {
				t.Errorf("UserThemeID.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestColorShade_Structure(t *testing.T) {
	shade := ColorShade{
		Shade50:  "255 255 255",
		Shade100: "250 250 250",
		Shade200: "245 245 245",
		Shade300: "240 240 240",
		Shade400: "235 235 235",
		Shade500: "230 230 230",
		Shade600: "225 225 225",
		Shade700: "220 220 220",
		Shade800: "215 215 215",
		Shade900: "210 210 210",
		Shade950: "205 205 205",
	}

	// Test JSON serialization
	data, err := json.Marshal(shade)
	if err != nil {
		t.Errorf("Failed to marshal ColorShade: %v", err)
		return
	}

	var unmarshaled ColorShade
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal ColorShade: %v", err)
		return
	}

	if unmarshaled.Shade500 != shade.Shade500 {
		t.Errorf("ColorShade.Shade500 = %v, want %v", unmarshaled.Shade500, shade.Shade500)
	}
}

func TestSemanticColors_Structure(t *testing.T) {
	colors := SemanticColors{
		Default:   "255 255 255",
		Secondary: "240 240 240",
		Tertiary:  "220 220 220",
		Inverse:   "0 0 0",
	}

	// Test JSON serialization
	data, err := json.Marshal(colors)
	if err != nil {
		t.Errorf("Failed to marshal SemanticColors: %v", err)
		return
	}

	var unmarshaled SemanticColors
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal SemanticColors: %v", err)
		return
	}

	if unmarshaled.Default != colors.Default {
		t.Errorf("SemanticColors.Default = %v, want %v", unmarshaled.Default, colors.Default)
	}
}

func TestThemeColors_Complete(t *testing.T) {
	themeColors := ThemeColors{
		Primary: ColorShade{
			Shade500: "0 205 171", // #00cdab
		},
		Secondary: ColorShade{
			Shade500: "31 142 250", // #1f8efa
		},
		Warning: ColorShade{
			Shade500: "255 193 7", // #ffc107
		},
		Danger: ColorShade{
			Shade500: "238 66 61", // #ee423d
		},
		Background: SemanticColors{
			Default: "255 255 255",
		},
		Surface: SemanticColors{
			Default: "249 250 251",
		},
		Text: SemanticColors{
			Default: "17 24 39",
		},
		Border: SemanticColors{
			Default: "229 231 235",
		},
	}

	// Test JSON serialization
	data, err := json.Marshal(themeColors)
	if err != nil {
		t.Errorf("Failed to marshal ThemeColors: %v", err)
		return
	}

	var unmarshaled ThemeColors
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal ThemeColors: %v", err)
		return
	}

	if unmarshaled.Primary.Shade500 != themeColors.Primary.Shade500 {
		t.Errorf("ThemeColors.Primary.Shade500 = %v, want %v",
			unmarshaled.Primary.Shade500, themeColors.Primary.Shade500)
	}
}

func TestUserTheme_UpdateColors(t *testing.T) {
	userTheme, err := NewUserTheme("user-123")
	if err != nil {
		t.Fatalf("Failed to create user theme: %v", err)
	}

	originalVersion := userTheme.Version
	originalUpdateTime := userTheme.UpdatedAt

	// Wait a moment to ensure timestamp difference
	time.Sleep(time.Millisecond * 10)

	newColors := ThemeColors{
		Primary:    ColorShade{Shade500: "255 0 0"},
		Secondary:  ColorShade{Shade500: "0 255 0"},
		Warning:    ColorShade{Shade500: "0 0 255"},
		Danger:     ColorShade{Shade500: "255 255 0"},
		Background: SemanticColors{Default: "100 100 100"},
		Surface:    SemanticColors{Default: "110 110 110"},
		Text:       SemanticColors{Default: "120 120 120"},
		Border:     SemanticColors{Default: "130 130 130"},
	}

	err = userTheme.UpdateColors(newColors)
	if err != nil {
		t.Errorf("UpdateColors() failed: %v", err)
		return
	}

	// Check version was incremented
	if userTheme.Version != originalVersion+1 {
		t.Errorf("Version = %v, want %v", userTheme.Version, originalVersion+1)
	}

	// Check timestamp was updated
	if !userTheme.UpdatedAt.After(originalUpdateTime) {
		t.Error("UpdatedAt should be updated after color change")
	}

	// Check colors were updated in light theme (current mode is light)
	if userTheme.LightTheme.Colors.Primary.Shade500 != newColors.Primary.Shade500 {
		t.Errorf("Light theme colors not updated correctly")
	}
}

func TestUserTheme_UpdateTypography(t *testing.T) {
	userTheme, err := NewUserTheme("user-123")
	if err != nil {
		t.Fatalf("Failed to create user theme: %v", err)
	}

	originalVersion := userTheme.Version

	newTypography := ThemeTypography{
		FontFamily: FontFamily{
			Sans: "Arial, sans-serif",
			Mono: "Courier, monospace",
		},
		FontSize: FontSize{
			Base: "18px",
			LG:   "22px",
		},
	}

	err = userTheme.UpdateTypography(newTypography)
	if err != nil {
		t.Errorf("UpdateTypography() failed: %v", err)
		return
	}

	// Check version was incremented
	if userTheme.Version != originalVersion+1 {
		t.Errorf("Version = %v, want %v", userTheme.Version, originalVersion+1)
	}

	// Check typography was updated
	if userTheme.LightTheme.Typography.FontFamily.Sans != newTypography.FontFamily.Sans {
		t.Errorf("Typography not updated correctly")
	}
}

func TestUserTheme_SwitchMode(t *testing.T) {
	userTheme, err := NewUserTheme("user-123")
	if err != nil {
		t.Fatalf("Failed to create user theme: %v", err)
	}

	// Initially light mode
	if userTheme.CurrentMode != ThemeModeLight {
		t.Fatalf("Initial mode should be light")
	}

	originalVersion := userTheme.Version

	// Switch to dark mode
	userTheme.SwitchMode()

	if userTheme.CurrentMode != ThemeModeDark {
		t.Errorf("Mode should be dark after switch")
	}
	if userTheme.Version != originalVersion+1 {
		t.Errorf("Version should be incremented after mode switch")
	}

	// Switch back to light mode
	userTheme.SwitchMode()

	if userTheme.CurrentMode != ThemeModeLight {
		t.Errorf("Mode should be light after second switch")
	}
}

func TestUserTheme_GetCurrentTheme(t *testing.T) {
	userTheme, err := NewUserTheme("user-123")
	if err != nil {
		t.Fatalf("Failed to create user theme: %v", err)
	}

	// Test light theme
	currentTheme := userTheme.GetCurrentTheme()
	if currentTheme.Name != "Privycs Light" {
		t.Errorf("Current theme name = %v, want 'Privycs Light'", currentTheme.Name)
	}

	// Switch to dark and test
	userTheme.SwitchMode()
	currentTheme = userTheme.GetCurrentTheme()
	if currentTheme.Name != "Privycs Dark" {
		t.Errorf("Current theme name = %v, want 'Privycs Dark'", currentTheme.Name)
	}
}

func TestUserTheme_JSONSerialization(t *testing.T) {
	userTheme, err := NewUserTheme("user-123")
	if err != nil {
		t.Fatalf("Failed to create user theme: %v", err)
	}

	// Test ToJSON
	data, err := userTheme.ToJSON()
	if err != nil {
		t.Errorf("ToJSON() failed: %v", err)
		return
	}

	// Test FromJSON
	recreatedTheme, err := FromJSON(data)
	if err != nil {
		t.Errorf("FromJSON() failed: %v", err)
		return
	}

	// Verify data integrity
	if recreatedTheme.ID != userTheme.ID {
		t.Errorf("ID mismatch: got %v, want %v", recreatedTheme.ID, userTheme.ID)
	}
	if recreatedTheme.UserID != userTheme.UserID {
		t.Errorf("UserID mismatch: got %v, want %v", recreatedTheme.UserID, userTheme.UserID)
	}
	if recreatedTheme.CurrentMode != userTheme.CurrentMode {
		t.Errorf("CurrentMode mismatch: got %v, want %v", recreatedTheme.CurrentMode, userTheme.CurrentMode)
	}
	if recreatedTheme.Version != userTheme.Version {
		t.Errorf("Version mismatch: got %v, want %v", recreatedTheme.Version, userTheme.Version)
	}
}

func TestThemeMode_Constants(t *testing.T) {
	tests := []struct {
		name      string
		mode      ThemeMode
		wantValid bool
	}{
		{
			name:      "valid light mode",
			mode:      ThemeModeLight,
			wantValid: true,
		},
		{
			name:      "valid dark mode",
			mode:      ThemeModeDark,
			wantValid: true,
		},
		{
			name:      "invalid mode",
			mode:      ThemeMode("invalid"),
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := tt.mode == ThemeModeLight || tt.mode == ThemeModeDark
			if isValid != tt.wantValid {
				t.Errorf("ThemeMode validation = %v, want %v", isValid, tt.wantValid)
			}
		})
	}

	// Test string values
	if string(ThemeModeLight) != "light" {
		t.Errorf("ThemeModeLight = %v, want 'light'", string(ThemeModeLight))
	}
	if string(ThemeModeDark) != "dark" {
		t.Errorf("ThemeModeDark = %v, want 'dark'", string(ThemeModeDark))
	}
}

// Benchmark tests for performance-critical operations
func BenchmarkNewUserTheme(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = NewUserTheme("user-123")
	}
}

func BenchmarkUserTheme_ToJSON(b *testing.B) {
	userTheme, _ := NewUserTheme("user-123")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = userTheme.ToJSON()
	}
}

func BenchmarkUserTheme_FromJSON(b *testing.B) {
	userTheme, _ := NewUserTheme("user-123")
	data, _ := userTheme.ToJSON()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = FromJSON(data)
	}
}

func BenchmarkUserTheme_SwitchMode(b *testing.B) {
	userTheme, _ := NewUserTheme("user-123")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		userTheme.SwitchMode()
	}
}
