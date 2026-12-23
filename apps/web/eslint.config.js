import js from '@eslint/js';
import prettier from 'eslint-config-prettier';
import reactHooks from 'eslint-plugin-react-hooks';
import reactRefresh from 'eslint-plugin-react-refresh';
import globals from 'globals';
import ts from 'typescript-eslint';

export default ts.config(
	js.configs.recommended,
	...ts.configs.recommended,
	{
		languageOptions: {
			globals: {
				...globals.browser,
				...globals.node
			}
		},
		plugins: {
			'react-hooks': reactHooks,
			'react-refresh': reactRefresh
		},
		rules: {
			...reactHooks.configs.recommended.rules,
			'react-refresh/only-export-components': ['warn', { allowConstantExport: true }]
		}
	},
	{
		files: ['src/routes/**/*.{ts,tsx}'],
		rules: {
			'react-refresh/only-export-components': 'off'
		}
	},
	prettier,
	{
		ignores: [
			'.output/**',
			'.nitro/**',
			'.tanstack/**',
			'dist/**',
			'coverage/**',
			'node_modules/**',
			'src/routeTree.gen.ts',
			'src/lib/api/schema.d.ts'
		]
	}
);
