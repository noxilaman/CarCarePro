import type { Config } from 'tailwindcss';

const config: Config = {
  content: ['./app/**/*.{ts,tsx}', './components/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        ink: '#121826',
        panel: '#f7f8fb',
        line: '#d8dde8',
        accent: '#0f766e',
        signal: '#c2410c',
      },
    },
  },
  plugins: [],
};

export default config;
