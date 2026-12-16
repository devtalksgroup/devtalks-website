import { copyFileSync } from 'node:fs';
// UI CSS/JS/fonts are committed under web/static; only HTMX is generated.
copyFileSync('node_modules/htmx.org/dist/htmx.min.js', 'web/static/htmx.min.js');
