/** @type {import('tailwindcss').Config} */
export default {
  darkMode: 'class',
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        brand: {
          50: '#eef2ff',
          100: '#e0e7ff',
          200: '#c7d2fe',
          400: '#7b93ff',
          500: '#4f6ef7',
          600: '#3f5ae0',
          700: '#2f45b8',
          900: '#0b1428',
        },
      },
      boxShadow: {
        card: '0 8px 26px rgba(15, 23, 42, 0.045)',
        'card-hover': '0 14px 34px rgba(15, 23, 42, 0.09)',
        hero: '0 18px 40px rgba(24, 42, 110, 0.24)',
      },
    },
  },
  plugins: [],
}
