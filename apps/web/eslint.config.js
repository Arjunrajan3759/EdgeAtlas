import js from '@eslint/js'
import ts from 'typescript-eslint'
import svelte from 'eslint-plugin-svelte'
export default [{ignores:['src/lib/generated/**']},js.configs.recommended,...ts.configs.recommended,...svelte.configs.recommended,{files:['**/*.svelte','**/*.svelte.ts'],languageOptions:{globals:{sessionStorage:'readonly',FormData:'readonly',SubmitEvent:'readonly',HTMLFormElement:'readonly',window:'readonly',location:'readonly',BroadcastChannel:'readonly',URLSearchParams:'readonly',document:'readonly',navigator:'readonly',localStorage:'readonly',clearTimeout:'readonly',setTimeout:'readonly',HTMLElement:'readonly',HTMLDialogElement:'readonly'},parserOptions:{parser:ts.parser}}}]
