import type { ReactElement } from 'react'
import { createFileRoute, redirect } from '@tanstack/react-router'
import { SetupEntry, SetupPending } from '@/features/setup/setup-entry'
import { Service } from '../../bindings/github.com/zeithrold/block/internal/desktop'

export const Route = createFileRoute('/setup')({
  beforeLoad: async () => {
    const setup = await Service.Setup().catch(() => null)
    if (setup?.skipped === true) {
      redirect({ to: '/', replace: true, throw: true })
    }
    return { setup }
  },
  pendingComponent: SetupPending,
  component: function SetupPage(): ReactElement {
    const { setup } = Route.useRouteContext()
    const navigate = Route.useNavigate()

    return (
      <SetupEntry
        initialSetup={setup}
        onSkip={async () => await navigate({ to: '/', replace: true })}
      />
    )
  },
})
