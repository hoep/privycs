package entities

import (
	"encoding/json"
	"fmt"
	"time"
)

// UserThemeID represents a unique identifier for user themes
type UserThemeID string

// ThemeMode represents the theme mode (light or dark)
type ThemeMode string

const (
	ThemeModeLight ThemeMode = "light"
	ThemeModeDark  ThemeMode = "dark"
)

// ColorShade represents all shades of a color
type ColorShade struct {
	Shade50  string `json:"50"`
	Shade100 string `json:"100"`
	Shade200 string `json:"200"`
	Shade300 string `json:"300"`
	Shade400 string `json:"400"`
	Shade500 string `json:"500"`
	Shade600 string `json:"600"`
	Shade700 string `json:"700"`
	Shade800 string `json:"800"`
	Shade900 string `json:"900"`
	Shade950 string `json:"950"`
}

// SemanticColors represents semantic color mappings
type SemanticColors struct {
	Default   string `json:"default"`
	Secondary string `json:"secondary,omitempty"`
	Tertiary  string `json:"tertiary,omitempty"`
	Inverse   string `json:"inverse,omitempty"`
}

// ThemeColors represents all theme colors
type ThemeColors struct {
	Primary    ColorShade     `json:"primary"`
	Secondary  ColorShade     `json:"secondary"`
	Warning    ColorShade     `json:"warning"`
	Danger     ColorShade     `json:"danger"`
	Background SemanticColors `json:"background"`
	Surface    SemanticColors `json:"surface"`
	Text       SemanticColors `json:"text"`
	Border     SemanticColors `json:"border"`
}

// FontFamily represents font family settings
type FontFamily struct {
	Sans string `json:"sans"`
	Mono string `json:"mono"`
}

// FontSize represents font size settings
type FontSize struct {
	XS   string `json:"xs"`
	SM   string `json:"sm"`
	Base string `json:"base"`
	LG   string `json:"lg"`
	XL   string `json:"xl"`
	XL2  string `json:"2xl"`
	XL3  string `json:"3xl"`
	XL4  string `json:"4xl"`
	XL5  string `json:"5xl"`
}

// ThemeTypography represents typography settings
type ThemeTypography struct {
	FontFamily FontFamily `json:"fontFamily"`
	FontSize   FontSize   `json:"fontSize"`
}

// Theme represents a complete theme configuration
type Theme struct {
	Name       string          `json:"name"`
	Colors     ThemeColors     `json:"colors"`
	Typography ThemeTypography `json:"typography"`
}

// UserTheme represents a user's theme preferences
type UserTheme struct {
	ID          UserThemeID `json:"id"`
	UserID      string      `json:"user_id"`
	LightTheme  Theme       `json:"light_theme"`
	DarkTheme   Theme       `json:"dark_theme"`
	CurrentMode ThemeMode   `json:"current_mode"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	Version     int         `json:"version"` // For optimistic locking
}

// NewUserTheme creates a new user theme with default values
func NewUserTheme(userID string) (*UserTheme, error) {
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	// Generate dynamic ID (CLAUDE.md compliance - no hardcoded values)
	themeID, err := generateUserThemeID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate theme ID: %w", err)
	}

	now := time.Now()

	// Create default themes
	lightTheme := createDefaultLightTheme()
	darkTheme := createDefaultDarkTheme()

	return &UserTheme{
		ID:          themeID,
		UserID:      userID,
		LightTheme:  lightTheme,
		DarkTheme:   darkTheme,
		CurrentMode: ThemeModeLight,
		CreatedAt:   now,
		UpdatedAt:   now,
		Version:     1,
	}, nil
}

// UpdateColors updates the color scheme for the current theme mode
func (ut *UserTheme) UpdateColors(colors ThemeColors) error {
	if ut.CurrentMode == ThemeModeDark {
		ut.DarkTheme.Colors = colors
	} else {
		ut.LightTheme.Colors = colors
	}
	ut.UpdatedAt = time.Now()
	ut.Version++
	return nil
}

// UpdateTypography updates the typography settings for the current theme mode
func (ut *UserTheme) UpdateTypography(typography ThemeTypography) error {
	if ut.CurrentMode == ThemeModeDark {
		ut.DarkTheme.Typography = typography
	} else {
		ut.LightTheme.Typography = typography
	}
	ut.UpdatedAt = time.Now()
	ut.Version++
	return nil
}

// SwitchMode switches between light and dark mode
func (ut *UserTheme) SwitchMode() {
	if ut.CurrentMode == ThemeModeDark {
		ut.CurrentMode = ThemeModeLight
	} else {
		ut.CurrentMode = ThemeModeDark
	}
	ut.UpdatedAt = time.Now()
	ut.Version++
}

// GetCurrentTheme returns the currently active theme
func (ut *UserTheme) GetCurrentTheme() Theme {
	if ut.CurrentMode == ThemeModeDark {
		return ut.DarkTheme
	}
	return ut.LightTheme
}

// ToJSON converts the user theme to JSON
func (ut *UserTheme) ToJSON() ([]byte, error) {
	return json.Marshal(ut)
}

// FromJSON creates a user theme from JSON
func FromJSON(data []byte) (*UserTheme, error) {
	var ut UserTheme
	if err := json.Unmarshal(data, &ut); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user theme: %w", err)
	}
	return &ut, nil
}

// Helper functions

func generateUserThemeID() (UserThemeID, error) {
	// Dynamic ID generation (CLAUDE.md compliance)
	timestamp := time.Now().UnixNano()
	return UserThemeID(fmt.Sprintf("theme_%d", timestamp)), nil
}

func createDefaultLightTheme() Theme {
	return Theme{
		Name: "Privycs Light",
		Colors: ThemeColors{
			Primary:   createPrimaryColorShade(),
			Secondary: createSecondaryColorShade(),
			Warning:   createWarningColorShade(),
			Danger:    createDangerColorShade(),
			Background: SemanticColors{
				Default:   "249 250 251",
				Secondary: "243 244 246",
				Tertiary:  "229 231 235",
			},
			Surface: SemanticColors{
				Default:   "255 255 255",
				Secondary: "249 250 251",
				Tertiary:  "243 244 246",
			},
			Text: SemanticColors{
				Default:   "17 24 39",
				Secondary: "75 85 99",
				Tertiary:  "156 163 175",
				Inverse:   "255 255 255",
			},
			Border: SemanticColors{
				Default:   "229 231 235",
				Secondary: "209 213 219",
			},
		},
		Typography: createDefaultTypography(),
	}
}

func createDefaultDarkTheme() Theme {
	return Theme{
		Name: "Privycs Dark",
		Colors: ThemeColors{
			Primary:   createPrimaryColorShade(),
			Secondary: createSecondaryColorShade(),
			Warning:   createWarningColorShade(),
			Danger:    createDangerColorShade(),
			Background: SemanticColors{
				Default:   "17 24 39",
				Secondary: "31 41 55",
				Tertiary:  "55 65 81",
			},
			Surface: SemanticColors{
				Default:   "31 41 55",
				Secondary: "55 65 81",
				Tertiary:  "75 85 99",
			},
			Text: SemanticColors{
				Default:   "243 244 246",
				Secondary: "209 213 219",
				Tertiary:  "156 163 175",
				Inverse:   "17 24 39",
			},
			Border: SemanticColors{
				Default:   "55 65 81",
				Secondary: "75 85 99",
			},
		},
		Typography: createDefaultTypography(),
	}
}

func createPrimaryColorShade() ColorShade {
	// Primary: #00cdab
	return ColorShade{
		Shade50:  "230 253 249",
		Shade100: "204 251 242",
		Shade200: "153 247 229",
		Shade300: "102 239 215",
		Shade400: "51 226 196",
		Shade500: "0 205 171",
		Shade600: "0 164 137",
		Shade700: "0 123 103",
		Shade800: "0 82 68",
		Shade900: "0 61 51",
		Shade950: "0 41 34",
	}
}

func createSecondaryColorShade() ColorShade {
	// Secondary: #1f8efa
	return ColorShade{
		Shade50:  "236 247 255",
		Shade100: "217 239 255",
		Shade200: "179 224 255",
		Shade300: "140 208 255",
		Shade400: "102 193 255",
		Shade500: "31 142 250",
		Shade600: "25 114 200",
		Shade700: "19 85 150",
		Shade800: "13 57 100",
		Shade900: "9 43 75",
		Shade950: "6 28 50",
	}
}

func createWarningColorShade() ColorShade {
	// Warning: #ffc107
	return ColorShade{
		Shade50:  "255 250 230",
		Shade100: "255 245 204",
		Shade200: "255 235 153",
		Shade300: "255 224 102",
		Shade400: "255 214 51",
		Shade500: "255 193 7",
		Shade600: "204 154 6",
		Shade700: "153 116 4",
		Shade800: "102 77 3",
		Shade900: "77 58 2",
		Shade950: "51 39 1",
	}
}

func createDangerColorShade() ColorShade {
	// Danger: #ee423d
	return ColorShade{
		Shade50:  "255 237 237",
		Shade100: "255 220 219",
		Shade200: "255 185 183",
		Shade300: "254 150 147",
		Shade400: "253 115 111",
		Shade500: "238 66 61",
		Shade600: "190 53 49",
		Shade700: "143 40 37",
		Shade800: "95 26 24",
		Shade900: "71 20 18",
		Shade950: "48 13 12",
	}
}

func createDefaultTypography() ThemeTypography {
	return ThemeTypography{
		FontFamily: FontFamily{
			Sans: "Inter, Segoe UI, Roboto, Helvetica Neue, Arial",
			Mono: "Fira Code, Cascadia Code, Consolas, Monaco",
		},
		FontSize: FontSize{
			XS:   "0.75rem",
			SM:   "0.875rem",
			Base: "1rem",
			LG:   "1.125rem",
			XL:   "1.25rem",
			XL2:  "1.5rem",
			XL3:  "1.875rem",
			XL4:  "2.25rem",
			XL5:  "3rem",
		},
	}
}
