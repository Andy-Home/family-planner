import js from '@eslint/js'
import pluginVue from 'eslint-plugin-vue'
import tseslint from 'typescript-eslint'
import vueParser from 'vue-eslint-parser'
import globals from 'globals' // ⬅️ 新增

export default tseslint.config(
  {
    ignores: ['dist/**', 'node_modules/**', 'vite.config.ts'],
  },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  ...pluginVue.configs['flat/recommended'],
  {
    files: ['**/*.vue', '**/*.ts'],
    languageOptions: {
      parser: vueParser,
      parserOptions: {
        parser: tseslint.parser,
        extraFileExtensions: ['.vue'],
        sourceType: 'module',
      },
      globals: {
        ...globals.browser, // ⬅️ 注入浏览器全局变量
        ...globals.node,    // ⬅️ 注入 Node 全局变量 (console, process 等)
      },
    },
  },
  {
    rules: {
      'vue/multi-word-component-names': 'off',
      'vue/require-default-prop': 'off', // 关掉 props 默认值警告（可选）
      '@typescript-eslint/no-explicit-any': 'off', // 暂时关闭 any 警告，后续慢慢改
      '@typescript-eslint/no-unused-vars': [
        'warn',
        { argsIgnorePattern: '^_', caughtErrorsIgnorePattern: '^_' }, // 允许以 _ 开头的忽略变量和 catch(e)
      ],
      'no-console': 'off', // 允许 console
      'no-empty': 'warn',
    },
  }
)