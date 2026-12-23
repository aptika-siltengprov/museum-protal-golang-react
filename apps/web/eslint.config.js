import js from '@eslint/js';
import prettier from 'eslint-config-prettier';
import reactHooks from 'eslint-plugin-react-hooks';
import reactRefresh from 'eslint-plugin-react-refresh';
import globals from 'globals';
import ts from 'typescript-eslint';

const featureEncapsulationPattern = {
	group: ['@/features/*/*'],
	message: 'Import from the feature entry point (@/features/<domain>) instead of internal files.'
};

const noRoutesPattern = {
	group: ['@/routes/*'],
	message: 'Dependency flow is one-way: routes -> features -> lib.'
};

const noFeaturesPattern = {
	group: ['@/features', '@/features/*'],
	message: 'lib must not depend on features (routes -> features -> lib).'
};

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
		files: ['src/**/*.{ts,tsx}'],
		rules: {
			'no-restricted-imports': [
				'error',
				{
					patterns: [featureEncapsulationPattern]
				}
			]
		}
	},
	{
		files: ['src/lib/**/*.{ts,tsx}'],
		rules: {
			'no-restricted-imports': [
				'error',
				{
					patterns: [noRoutesPattern, noFeaturesPattern]
				}
			]
		}
	},
	{
		files: ['src/features/**/*.{ts,tsx}'],
		rules: {
			'no-restricted-imports': [
				'error',
				{
					patterns: [featureEncapsulationPattern, noRoutesPattern]
				}
			]
		}
	},
	{
		files: ['src/features/*/model.ts', 'src/features/*/model.*.ts'],
		rules: {
			'no-restricted-imports': [
				'error',
				{
					patterns: [
						featureEncapsulationPattern,
						noRoutesPattern,
						{ group: ['react', 'react-*'], message: 'Domain models must stay framework-free.' },
						{ group: ['@tanstack/*'], message: 'Domain models must not depend on TanStack.' },
						{
							group: ['@/lib/api', '@/lib/api/*'],
							message: 'Keep API calls in queries.ts, not model.ts.'
						}
					]
				}
			]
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
			'src/components/ui/**',
			'src/routeTree.gen.ts',
			'src/lib/api/schema.d.ts'
		]
	}
);
