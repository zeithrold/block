import type { ReactNode } from 'react'
import { createContext } from 'react'

export type AppBarLeadingGroup = { children: ReactNode }

export const AppBarLeadingContext = createContext<
  ((id: string, group: AppBarLeadingGroup | null) => void) | null
>(null)
