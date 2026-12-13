// Makes public/og.png, the image of a link preview, from the text below. The
// image is committed, because the fonts of the computer that runs this script
// decide how it looks, and the build must not depend on them. Run it when the
// words change:
//
//   node scripts/og.mjs

import sharp from "sharp";

const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="630" viewBox="0 0 1200 630">
  <rect width="1200" height="630" fill="#1e1035"/>
  <rect x="0" y="0" width="1200" height="10" fill="#a78bfa"/>
  <g transform="translate(80 90) scale(1.9)">
  <rect width="64" height="64" rx="14" fill="#5b21b6"/>
  <!-- A database drum between the braces of a template. -->
  <g fill="none" stroke="#f5f3ff" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round">
    <ellipse cx="32" cy="22" rx="10" ry="4" fill="#c4b5fd" stroke="#c4b5fd"/>
    <path d="M22 22v19c0 2.200 4.500 4 10 4s10-1.800 10-4V22"/>
    <path d="M22 31.500c0 2.200 4.500 4 10 4s10-1.800 10-4" opacity=".6"/>
    <path d="M14 14c-3 0-4 1.500-4 4v8c0 2.500-1 4-3 6 2 2 3 3.500 3 6v8c0 2.500 1 4 4 4"/>
    <path d="M50 14c3 0 4 1.500 4 4v8c0 2.500 1 4 3 6-2 2-3 3.500-3 6v8c0 2.500-1 4-4 4"/>
  </g>
  </g>
  <text x="230" y="185" font-family="DejaVu Sans, Arial, sans-serif" font-size="96" font-weight="700" fill="#f5f3ff">dbtpl</text>
  <text x="80" y="330" font-family="DejaVu Sans, Arial, sans-serif" font-size="54" font-weight="700" fill="#ffffff">Go code from a database schema</text>
  <text x="80" y="400" font-family="DejaVu Sans, Arial, sans-serif" font-size="32" fill="#ddd6fe">Types and queries, JSON, YAML, diagrams and CREATE scripts.</text>
  <text x="80" y="446" font-family="DejaVu Sans, Arial, sans-serif" font-size="32" fill="#ddd6fe">From a schema or a query. Your own templates.</text>
  <rect x="80" y="500" width="1040" height="2" fill="#3b2366"/>
  <text x="80" y="562" font-family="DejaVu Sans Mono, monospace" font-size="30" fill="#c4b5fd">go install github.com/xo/dbtpl@latest</text>
  <text x="1120" y="562" text-anchor="end" font-family="DejaVu Sans Mono, monospace" font-size="30" fill="#ddd6fe">dbtpl.xoxo.sh</text>
</svg>`;

await sharp(Buffer.from(svg))
  .png({ compressionLevel: 9 })
  .toFile(new URL("../public/og.png", import.meta.url).pathname);
