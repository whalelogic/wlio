/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    "./template/**/*.templ",
  ],
  theme: {
    extend: {
      colors: {
        canvas: "#0a0e17",
        panel: "#10151f",
        line: "#1f2733",
        accent: "#5b8def",
        mint: "#34d399",
        coral: "#f87171",
      },
      fontFamily: {
        mono: ["SFMono-Regular", "Consolas", "Liberation Mono", "Menlo", "monospace"],
      },
    },
  },
  plugins: [],
};
