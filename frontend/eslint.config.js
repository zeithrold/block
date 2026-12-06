import ztd from '@ztd-me/eslint'

export default ztd({
  ignores: [
    'bindings/**',
    'dist/**',
    'pnpm-lock.yaml',
  ],
  typescript: {
    tsconfigPath: 'tsconfig.json',
    tsconfigRootDir: import.meta.dirname,
  },
})
