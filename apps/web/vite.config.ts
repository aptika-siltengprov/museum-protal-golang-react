import tailwindcss from '@tailwindcss/vite';
import { tanstackStart } from '@tanstack/react-start/plugin/vite';
import viteReact from '@vitejs/plugin-react';
import { nitro } from 'nitro/vite';
import { defineConfig } from 'vitest/config';

export default defineConfig({
	resolve: {
		tsconfigPaths: true
	},
	plugins: [tailwindcss(), tanstackStart(), viteReact(), nitro()],
	server: {
		port: process.env.WEB_PORT ? Number(process.env.WEB_PORT) : 5173,
		proxy: {
			'/api': {
				target: process.env.API_BASE_URL ?? 'http://localhost:8080',
				changeOrigin: false
			}
		}
	},
	test: {
		include: ['src/**/*.{test,spec}.{ts,tsx}'],
		environment: 'jsdom',
		setupFiles: ['./src/test/setup.ts']
	}
});
