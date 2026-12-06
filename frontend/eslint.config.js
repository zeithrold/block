import ztd from '@ztd-me/eslint'

export default ztd({
  react: true,
  ignores: [
    'bindings/**',
    'dist/**',
    'pnpm-lock.yaml',
    'src/routeTree.gen.ts',
  ],
  typescript: {
    tsconfigPath: 'tsconfig.json',
    tsconfigRootDir: import.meta.dirname,
  },
})
