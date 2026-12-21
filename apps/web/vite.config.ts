import {sveltekit} from '@sveltejs/kit/vite'
import tailwind from '@tailwindcss/vite'
import {defineConfig} from 'vitest/config'
export default defineConfig({plugins:[tailwind(),sveltekit()],server:{proxy:{'/rpc':{target:process.env.API_TARGET || 'http://api:8080',rewrite:path=>path.replace(/^\/rpc/,'')}}},test:{include:['src/**/*.test.ts']}})
