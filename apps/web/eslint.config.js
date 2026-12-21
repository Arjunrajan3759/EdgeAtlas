import js from '@eslint/js'
import ts from 'typescript-eslint'
import svelte from 'eslint-plugin-svelte'
export default [{ignores:['src/lib/generated/**']},js.configs.recommended,...ts.configs.recommended,...svelte.configs.recommended,{files:['**/*.svelte'],languageOptions:{parserOptions:{parser:ts.parser}}}]
