import js from '@eslint/js';
import prettier from 'eslint-config-prettier';
import reactHooks from 'eslint-plugin-react-hooks';
import reactRefresh from 'eslint-plugin-react-refresh';
import globals from 'globals';
import ts from 'typescript-eslint';

const SHADCN_UI_IMPORT_PATTERN = /^@\/components\/ui(\/|$)/;
const VISUAL_OVERRIDE_CLASS_PATTERN =
	/^(bg-|text-|border($|-)|ring($|-)|shadow($|-)|rounded($|-)|p-|px-|py-|pt-|pr-|pb-|pl-|font-|tracking-|leading-|opacity-|outline($|-)|fill-|stroke-)/;

function collectClassStrings(node) {
	if (!node) return [];
	if (node.type === 'Literal' && typeof node.value === 'string') {
		return [node.value];
	}
	if (node.type === 'TemplateLiteral') {
		return node.quasis.map((q) => q.value.cooked ?? '');
	}
	if (node.type === 'JSXExpressionContainer') {
		return collectClassStrings(node.expression);
	}
	if (node.type === 'CallExpression') {
		return node.arguments.flatMap(collectClassStrings);
	}
	if (node.type === 'ConditionalExpression') {
		return [...collectClassStrings(node.consequent), ...collectClassStrings(node.alternate)];
	}
	if (node.type === 'LogicalExpression') {
		return [...collectClassStrings(node.left), ...collectClassStrings(node.right)];
	}
	return [];
}

function findVisualOverrideClass(classString) {
	for (const rawToken of classString.split(/\s+/)) {
		if (!rawToken) continue;
		const baseToken = rawToken.slice(rawToken.lastIndexOf(':') + 1).replace(/^!/, '');
		if (VISUAL_OVERRIDE_CLASS_PATTERN.test(baseToken)) {
			return rawToken;
		}
	}
	return null;
}

const localPlugin = {
	rules: {
		'no-shadcn-style-override': {
			meta: {
				type: 'problem',
				schema: []
			},
			create(context) {
				const uiComponents = new Set();
				return {
					ImportDeclaration(node) {
						if (
							typeof node.source.value !== 'string' ||
							!SHADCN_UI_IMPORT_PATTERN.test(node.source.value)
						) {
							return;
						}
						for (const spec of node.specifiers) {
							if (spec.type === 'ImportSpecifier' || spec.type === 'ImportDefaultSpecifier') {
								uiComponents.add(spec.local.name);
							}
						}
					},
					JSXOpeningElement(node) {
						if (node.name.type !== 'JSXIdentifier' || !uiComponents.has(node.name.name)) {
							return;
						}
						for (const attr of node.attributes) {
							if (attr.type !== 'JSXAttribute' || attr.name.type !== 'JSXIdentifier') {
								continue;
							}
							if (attr.name.name === 'style') {
								context.report({
									node: attr,
									message: `Avoid inline style overrides on shadcn/ui component <${node.name.name}>; use built-in variant/size props or a layout wrapper.`
								});
							}
							if (attr.name.name === 'className') {
								for (const str of collectClassStrings(attr.value)) {
									const offending = findVisualOverrideClass(str);
									if (offending) {
										context.report({
											node: attr,
											message: `Avoid overriding default shadcn/ui visual style "${offending}" on <${node.name.name}>; use built-in variant/size props or a layout wrapper.`
										});
										break;
									}
								}
							}
						}
					}
				};
			}
		}
	}
};

const featureEncapsulationPattern = {
	group: ['@/features/*/*'],
	message: 'Import from the feature entry point (@/features/<domain>) instead of internal files.'
};

const noRoutesFromFeaturesPattern = {
	group: ['@/routes/*'],
	message: 'Features must not depend on routes.'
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
			local: localPlugin,
			'react-hooks': reactHooks,
			'react-refresh': reactRefresh
		},
		rules: {
			...reactHooks.configs.recommended.rules,
			'react-refresh/only-export-components': ['warn', { allowConstantExport: true }],
			'local/no-shadcn-style-override': 'error'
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
		files: ['src/features/**/*.{ts,tsx}'],
		rules: {
			'no-restricted-imports': [
				'error',
				{
					patterns: [featureEncapsulationPattern, noRoutesFromFeaturesPattern]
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
						noRoutesFromFeaturesPattern,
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
