/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{vue,js,ts,jsx,tsx}",
  ],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        // VPN protocol brand colors (single source: --color-proto-* in
        // default.css; light/dark variants flip automatically). Use as
        // bg-proto-ipsec/10, text-proto-openvpn, ring-proto-wireguard, etc.
        'proto-wireguard': 'rgba(var(--color-proto-wireguard) / <alpha-value>)',
        'proto-openvpn': 'rgba(var(--color-proto-openvpn) / <alpha-value>)',
        'proto-ipsec': 'rgba(var(--color-proto-ipsec) / <alpha-value>)',
        'proto-amneziawg': 'rgba(var(--color-proto-amneziawg) / <alpha-value>)',
        // Dynamic theme colors using CSS custom properties
        primary: {
          50: 'rgba(var(--color-primary-50) / <alpha-value>)',
          100: 'rgba(var(--color-primary-100) / <alpha-value>)',
          200: 'rgba(var(--color-primary-200) / <alpha-value>)',
          300: 'rgba(var(--color-primary-300) / <alpha-value>)',
          400: 'rgba(var(--color-primary-400) / <alpha-value>)',
          500: 'rgba(var(--color-primary-500) / <alpha-value>)',
          600: 'rgba(var(--color-primary-600) / <alpha-value>)',
          700: 'rgba(var(--color-primary-700) / <alpha-value>)',
          800: 'rgba(var(--color-primary-800) / <alpha-value>)',
          900: 'rgba(var(--color-primary-900) / <alpha-value>)',
          950: 'rgba(var(--color-primary-950) / <alpha-value>)',
        },
        secondary: {
          50: 'rgba(var(--color-secondary-50) / <alpha-value>)',
          100: 'rgba(var(--color-secondary-100) / <alpha-value>)',
          200: 'rgba(var(--color-secondary-200) / <alpha-value>)',
          300: 'rgba(var(--color-secondary-300) / <alpha-value>)',
          400: 'rgba(var(--color-secondary-400) / <alpha-value>)',
          500: 'rgba(var(--color-secondary-500) / <alpha-value>)',
          600: 'rgba(var(--color-secondary-600) / <alpha-value>)',
          700: 'rgba(var(--color-secondary-700) / <alpha-value>)',
          800: 'rgba(var(--color-secondary-800) / <alpha-value>)',
          900: 'rgba(var(--color-secondary-900) / <alpha-value>)',
          950: 'rgba(var(--color-secondary-950) / <alpha-value>)',
        },
        warning: {
          50: 'rgba(var(--color-warning-50) / <alpha-value>)',
          100: 'rgba(var(--color-warning-100) / <alpha-value>)',
          200: 'rgba(var(--color-warning-200) / <alpha-value>)',
          300: 'rgba(var(--color-warning-300) / <alpha-value>)',
          400: 'rgba(var(--color-warning-400) / <alpha-value>)',
          500: 'rgba(var(--color-warning-500) / <alpha-value>)',
          600: 'rgba(var(--color-warning-600) / <alpha-value>)',
          700: 'rgba(var(--color-warning-700) / <alpha-value>)',
          800: 'rgba(var(--color-warning-800) / <alpha-value>)',
          900: 'rgba(var(--color-warning-900) / <alpha-value>)',
          950: 'rgba(var(--color-warning-950) / <alpha-value>)',
        },
        danger: {
          50: 'rgba(var(--color-danger-50) / <alpha-value>)',
          100: 'rgba(var(--color-danger-100) / <alpha-value>)',
          200: 'rgba(var(--color-danger-200) / <alpha-value>)',
          300: 'rgba(var(--color-danger-300) / <alpha-value>)',
          400: 'rgba(var(--color-danger-400) / <alpha-value>)',
          500: 'rgba(var(--color-danger-500) / <alpha-value>)',
          600: 'rgba(var(--color-danger-600) / <alpha-value>)',
          700: 'rgba(var(--color-danger-700) / <alpha-value>)',
          800: 'rgba(var(--color-danger-800) / <alpha-value>)',
          900: 'rgba(var(--color-danger-900) / <alpha-value>)',
          950: 'rgba(var(--color-danger-950) / <alpha-value>)',
        },
        // Theme-driven semantic colors (success, error, info)
        // These are dynamically set by the chart theme system
        success: {
          50: 'rgba(var(--color-success-50) / <alpha-value>)',
          100: 'rgba(var(--color-success-100) / <alpha-value>)',
          200: 'rgba(var(--color-success-200) / <alpha-value>)',
          300: 'rgba(var(--color-success-300) / <alpha-value>)',
          400: 'rgba(var(--color-success-400) / <alpha-value>)',
          500: 'rgba(var(--color-success-500) / <alpha-value>)',
          600: 'rgba(var(--color-success-600) / <alpha-value>)',
          700: 'rgba(var(--color-success-700) / <alpha-value>)',
          800: 'rgba(var(--color-success-800) / <alpha-value>)',
          900: 'rgba(var(--color-success-900) / <alpha-value>)',
          950: 'rgba(var(--color-success-950) / <alpha-value>)',
        },
        error: {
          50: 'rgba(var(--color-error-50) / <alpha-value>)',
          100: 'rgba(var(--color-error-100) / <alpha-value>)',
          200: 'rgba(var(--color-error-200) / <alpha-value>)',
          300: 'rgba(var(--color-error-300) / <alpha-value>)',
          400: 'rgba(var(--color-error-400) / <alpha-value>)',
          500: 'rgba(var(--color-error-500) / <alpha-value>)',
          600: 'rgba(var(--color-error-600) / <alpha-value>)',
          700: 'rgba(var(--color-error-700) / <alpha-value>)',
          800: 'rgba(var(--color-error-800) / <alpha-value>)',
          900: 'rgba(var(--color-error-900) / <alpha-value>)',
          950: 'rgba(var(--color-error-950) / <alpha-value>)',
        },
        info: {
          50: 'rgba(var(--color-info-50) / <alpha-value>)',
          100: 'rgba(var(--color-info-100) / <alpha-value>)',
          200: 'rgba(var(--color-info-200) / <alpha-value>)',
          300: 'rgba(var(--color-info-300) / <alpha-value>)',
          400: 'rgba(var(--color-info-400) / <alpha-value>)',
          500: 'rgba(var(--color-info-500) / <alpha-value>)',
          600: 'rgba(var(--color-info-600) / <alpha-value>)',
          700: 'rgba(var(--color-info-700) / <alpha-value>)',
          800: 'rgba(var(--color-info-800) / <alpha-value>)',
          900: 'rgba(var(--color-info-900) / <alpha-value>)',
          950: 'rgba(var(--color-info-950) / <alpha-value>)',
        },
        'proto-wireguard': {
          50: 'rgba(var(--color-proto-wireguard-50) / <alpha-value>)',
          100: 'rgba(var(--color-proto-wireguard-100) / <alpha-value>)',
          200: 'rgba(var(--color-proto-wireguard-200) / <alpha-value>)',
          300: 'rgba(var(--color-proto-wireguard-300) / <alpha-value>)',
          400: 'rgba(var(--color-proto-wireguard-400) / <alpha-value>)',
          500: 'rgba(var(--color-proto-wireguard-500) / <alpha-value>)',
          600: 'rgba(var(--color-proto-wireguard-600) / <alpha-value>)',
          700: 'rgba(var(--color-proto-wireguard-700) / <alpha-value>)',
          800: 'rgba(var(--color-proto-wireguard-800) / <alpha-value>)',
          900: 'rgba(var(--color-proto-wireguard-900) / <alpha-value>)',
          950: 'rgba(var(--color-proto-wireguard-950) / <alpha-value>)',
        },
        'proto-openvpn': {
          50: 'rgba(var(--color-proto-openvpn-50) / <alpha-value>)',
          100: 'rgba(var(--color-proto-openvpn-100) / <alpha-value>)',
          200: 'rgba(var(--color-proto-openvpn-200) / <alpha-value>)',
          300: 'rgba(var(--color-proto-openvpn-300) / <alpha-value>)',
          400: 'rgba(var(--color-proto-openvpn-400) / <alpha-value>)',
          500: 'rgba(var(--color-proto-openvpn-500) / <alpha-value>)',
          600: 'rgba(var(--color-proto-openvpn-600) / <alpha-value>)',
          700: 'rgba(var(--color-proto-openvpn-700) / <alpha-value>)',
          800: 'rgba(var(--color-proto-openvpn-800) / <alpha-value>)',
          900: 'rgba(var(--color-proto-openvpn-900) / <alpha-value>)',
          950: 'rgba(var(--color-proto-openvpn-950) / <alpha-value>)',
        },
        'proto-ipsec': {
          50: 'rgba(var(--color-proto-ipsec-50) / <alpha-value>)',
          100: 'rgba(var(--color-proto-ipsec-100) / <alpha-value>)',
          200: 'rgba(var(--color-proto-ipsec-200) / <alpha-value>)',
          300: 'rgba(var(--color-proto-ipsec-300) / <alpha-value>)',
          400: 'rgba(var(--color-proto-ipsec-400) / <alpha-value>)',
          500: 'rgba(var(--color-proto-ipsec-500) / <alpha-value>)',
          600: 'rgba(var(--color-proto-ipsec-600) / <alpha-value>)',
          700: 'rgba(var(--color-proto-ipsec-700) / <alpha-value>)',
          800: 'rgba(var(--color-proto-ipsec-800) / <alpha-value>)',
          900: 'rgba(var(--color-proto-ipsec-900) / <alpha-value>)',
          950: 'rgba(var(--color-proto-ipsec-950) / <alpha-value>)',
        },
        'proto-generic': {
          50: 'rgba(var(--color-proto-generic-50) / <alpha-value>)',
          100: 'rgba(var(--color-proto-generic-100) / <alpha-value>)',
          200: 'rgba(var(--color-proto-generic-200) / <alpha-value>)',
          300: 'rgba(var(--color-proto-generic-300) / <alpha-value>)',
          400: 'rgba(var(--color-proto-generic-400) / <alpha-value>)',
          500: 'rgba(var(--color-proto-generic-500) / <alpha-value>)',
          600: 'rgba(var(--color-proto-generic-600) / <alpha-value>)',
          700: 'rgba(var(--color-proto-generic-700) / <alpha-value>)',
          800: 'rgba(var(--color-proto-generic-800) / <alpha-value>)',
          900: 'rgba(var(--color-proto-generic-900) / <alpha-value>)',
          950: 'rgba(var(--color-proto-generic-950) / <alpha-value>)',
        },
        // Modal/dialog backdrop, driven by --ui-modal-overlay from the UI theme store
        overlay: 'var(--ui-modal-overlay)',
        // Semantic color mappings using CSS variables
        background: {
          DEFAULT: 'rgba(var(--color-background) / <alpha-value>)',
          secondary: 'rgba(var(--color-background-secondary) / <alpha-value>)',
          tertiary: 'rgba(var(--color-background-tertiary) / <alpha-value>)',
        },
        surface: {
          DEFAULT: 'rgba(var(--color-surface) / <alpha-value>)',
          secondary: 'rgba(var(--color-surface-secondary) / <alpha-value>)',
          tertiary: 'rgba(var(--color-surface-tertiary) / <alpha-value>)',
          hover: 'rgba(var(--color-surface-hover) / <alpha-value>)',
        },
        muted: {
          DEFAULT: 'rgba(var(--color-muted) / <alpha-value>)',
        },
        text: {
          DEFAULT: 'rgba(var(--color-text) / <alpha-value>)',
          secondary: 'rgba(var(--color-text-secondary) / <alpha-value>)',
          tertiary: 'rgba(var(--color-text-tertiary) / <alpha-value>)',
          inverse: 'rgba(var(--color-text-inverse) / <alpha-value>)',
        },
        border: {
          DEFAULT: 'rgba(var(--color-border) / <alpha-value>)',
          secondary: 'rgba(var(--color-border-secondary) / <alpha-value>)',
        }
      },
      fontFamily: {
        sans: ['var(--font-sans)', 'system-ui', 'sans-serif'],
        mono: ['var(--font-mono)', 'monospace'],
      },
      fontSize: {
        'xs': 'var(--text-xs)',
        'sm': 'var(--text-sm)',
        'base': 'var(--text-base)',
        'lg': 'var(--text-lg)',
        'xl': 'var(--text-xl)',
        '2xl': 'var(--text-2xl)',
        '3xl': 'var(--text-3xl)',
        '4xl': 'var(--text-4xl)',
        '5xl': 'var(--text-5xl)',
      },
      animation: {
        'slide-in': 'slideIn 0.2s ease-out',
        'slide-out': 'slideOut 0.2s ease-in',
        'fade-in': 'fadeIn 0.2s ease-out',
        'fade-out': 'fadeOut 0.2s ease-in',
      },
      keyframes: {
        slideIn: {
          '0%': { transform: 'translateX(-100%)' },
          '100%': { transform: 'translateX(0)' },
        },
        slideOut: {
          '0%': { transform: 'translateX(0)' },
          '100%': { transform: 'translateX(-100%)' },
        },
        fadeIn: {
          '0%': { opacity: '0' },
          '100%': { opacity: '1' },
        },
        fadeOut: {
          '0%': { opacity: '1' },
          '100%': { opacity: '0' },
        },
      },
    },
  },
  plugins: [
    require('@tailwindcss/forms'),
    require('@tailwindcss/typography'),
    require('@tailwindcss/aspect-ratio'),
    function({ addUtilities }) {
      addUtilities({
        '.scrollbar-hide': {
          /* Firefox */
          'scrollbar-width': 'none',
          /* Safari and Chrome */
          '&::-webkit-scrollbar': {
            display: 'none'
          }
        },
        /* Hover brightness utilities - work with any background color */
        '.hover-brighten': {
          'transition': 'filter 0.15s ease-in-out'
        },
        /* Dark mode: brighten on hover */
        '.dark .hover-brighten:hover': {
          'filter': 'brightness(1.1)'
        },
        /* Light mode: darken on hover */
        ':not(.dark) .hover-brighten:hover': {
          'filter': 'brightness(0.97)'
        },
        /* Stronger brightness effect */
        '.hover-brighten-strong': {
          'transition': 'filter 0.15s ease-in-out'
        },
        '.dark .hover-brighten-strong:hover': {
          'filter': 'brightness(1.15)'
        },
        ':not(.dark) .hover-brighten-strong:hover': {
          'filter': 'brightness(0.94)'
        },
        /* Subtle brightness effect */
        '.hover-brighten-subtle': {
          'transition': 'filter 0.15s ease-in-out'
        },
        '.dark .hover-brighten-subtle:hover': {
          'filter': 'brightness(1.05)'
        },
        ':not(.dark) .hover-brighten-subtle:hover': {
          'filter': 'brightness(0.98)'
        }
      })
    }
  ],
}
