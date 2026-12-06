import type { ReactElement } from 'react'
import type { AuthlibStep } from './use-sign-in-status'
import { Server } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Card, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'

export function AuthlibServerCard({ step }: { step: AuthlibStep | null }): ReactElement | null {
  const { t } = useTranslation()
  if (step?.kind !== 'credentials' || step.server === null) {
    return null
  }
  const { server } = step
  const unnamed = server.name === ''
  return (
    <Card size="sm">
      <CardHeader className="flex items-center gap-3">
        <Avatar size="lg" aria-hidden="true" className="overflow-hidden rounded-md after:rounded-md">
          {server.icon !== '' && <AvatarImage src={server.icon} alt="" className="rounded-none object-contain" />}
          <AvatarFallback className="rounded-none"><Server className="size-5" /></AvatarFallback>
        </Avatar>
        <div className="min-w-0">
          <CardTitle>{unnamed ? server.url : server.name}</CardTitle>
          <CardDescription>{unnamed ? t('account.authlib.providerLabel') : server.url}</CardDescription>
        </div>
      </CardHeader>
    </Card>
  )
}
