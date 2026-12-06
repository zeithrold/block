import { createHashHistory, createRouter } from '@tanstack/react-router'
import { routeTree } from '../routeTree.gen'

export const router = createRouter({
  routeTree,
  history: createHashHistory(),
})

declare module '@tanstack/react-router' {
  // eslint-disable-next-line ts/consistent-type-definitions -- TanStack Router uses interface merging for registration.
  interface Register {
    router: typeof router
  }
}
