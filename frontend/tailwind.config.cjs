/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        bg: "var(--bg)",
        panel: "var(--panel)",
        line: "var(--line)",
        text: "var(--text)",
        muted: "var(--muted)",
        accent: "var(--accent)",
        danger: "var(--danger)",
        ok: "var(--ok)"
      },
      boxShadow: {
        glass: "0 20px 60px rgba(0,0,0,0.15)"
      }
    }
  },
  plugins: []
};
