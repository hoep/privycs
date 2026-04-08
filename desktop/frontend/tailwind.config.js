/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{vue,js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        primary: {
          50: '#eef7ff',
          100: '#d9ecff',
          200: '#bce0ff',
          300: '#8eccff',
          400: '#59b0ff',
          500: '#3b8eff',
          600: '#1e6df5',
          700: '#1757e1',
          800: '#1946b6',
          900: '#1a3f8f',
          950: '#152857',
        },
      },
    },
  },
  plugins: [],
}
