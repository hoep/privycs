/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        primary: {
          50: '#e6fdf9',
          100: '#ccfbf2',
          200: '#99f7e6',
          300: '#66f3d9',
          400: '#33efcd',
          500: '#00cdab',
          600: '#00a48a',
          700: '#007b67',
          800: '#005245',
          900: '#002922',
        },
        secondary: {
          500: '#1f8efa',
        },
      },
      fontFamily: {
        sans: ['Inter', 'system-ui', 'sans-serif'],
        mono: ['Fira Code', 'monospace'],
      },
    },
  },
  plugins: [],
}
