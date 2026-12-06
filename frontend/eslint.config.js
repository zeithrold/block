import ztd from '@ztd-me/eslint'

export default ztd({
  react: true,
  ignores: [
    'bindings/**',
    'components.json',
    'dist/**',
    'pnpm-lock.yaml',
    'src/components/ui/**',
    'src/lib/utils.ts',
    'src/routeTree.gen.ts',
  ],
  typescript: {
    tsconfigPath: 'tsconfig.json',
    tsconfigRootDir: import.meta.dirname,
  },
})
