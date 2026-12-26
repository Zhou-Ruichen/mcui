import { readdirSync, unlinkSync } from 'node:fs';
import { join } from 'node:path';
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  base: '/',
  // Master rewrites entry HTML at request time. Resolve lazy JS/CSS preloads
  // against their importing chunk so deep links also honor the panel base path.
  experimental: {
    renderBuiltUrl: (_file, { hostType }) => ({ relative: hostType === 'js' }),
  },
  plugins: [
    react(),
    {
      name: 'mcui-prune-stale-chunks',
      apply: 'build',
      // dist also contains embed.go, so Vite cannot empty it. Only prune old
      // hashed chunks after the new bundle has been written successfully.
      writeBundle({ dir }, bundle) {
        if (!dir || !Object.keys(bundle).some(name => name.startsWith('assets/'))) return;
        const assets = join(dir, 'assets');
        for (const file of readdirSync(assets, { withFileTypes: true })) {
          if (file.isFile() && /-[\w-]{8}\.(js|css)$/.test(file.name) && !(`assets/${file.name}` in bundle)) {
            unlinkSync(join(assets, file.name));
          }
        }
      },
    },
  ],
  build: {
    outDir: '../internal/master/dist',
    emptyOutDir: false,
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (!id.includes('node_modules')) return undefined;
          if (id.includes('/react-dom/') || id.includes('/react/') || id.includes('/react-router')) {
            return 'react-vendor';
          }
          if (id.includes('/@tanstack/react-query/')) {
            return 'query-vendor';
          }
          if (id.includes('/dayjs/')) {
            return 'dayjs-vendor';
          }
          if (id.includes('/qrcode.react/')) {
            return 'qrcode-vendor';
          }
          return undefined;
        },
      },
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:2053',
        changeOrigin: true,
        ws: true,
      },
      '/sub': {
        target: 'http://127.0.0.1:2053',
        changeOrigin: true,
      },
      '/dl': {
        target: 'http://127.0.0.1:2053',
        changeOrigin: true,
      },
      '/install-agent.sh': {
        target: 'http://127.0.0.1:2053',
        changeOrigin: true,
      },
    },
  },
});
