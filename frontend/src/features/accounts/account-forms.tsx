import type { ReactElement } from 'react'
import type { SignInServer } from '../../../bindings/github.com/zeithrold/block/internal/desktop'
import { useId } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

export function AccountField({ provider, value, onSubmit, busy }: {
  provider: 'offline' | 'authlib'
  value: string
  onSubmit: (value: string) => void
  busy: boolean
}): ReactElement {
  const { t } = useTranslation()
  const id = useId()
  const offline = provider === 'offline'

  return (
    <form
      className="space-y-4"
      onSubmit={(event) => {
        event.preventDefault()
        const input = new FormData(event.currentTarget).get('value')
        if (typeof input === 'string' && input.trim() !== '') {
          onSubmit(input.trim())
        }
      }}
    >
      <div className="space-y-1.5">
        <label htmlFor={id} className="text-sm font-medium">
          {t(offline ? 'account.offline.name' : 'account.authlib.server')}
        </label>
        <Input
          id={id}
          name="value"
          defaultValue={value}
          placeholder={offline ? undefined : 'https://skin.example.net/api/yggdrasil/'}
          pattern={offline ? '[A-Za-z0-9_]{1,16}' : undefined}
          maxLength={offline ? 16 : 2048}
          aria-describedby={offline ? `${id}-hint` : undefined}
          spellCheck={false}
          autoCapitalize="none"
          disabled={busy}
          required
        />
        {offline
          ? <p id={`${id}-hint`} className="text-xs text-muted-foreground">{t('account.offline.hint')}</p>
          : null}
      </div>
      <Button type="submit" disabled={busy}>{t(offline ? 'account.offline.add' : 'common.continue')}</Button>
    </form>
  )
}

export function AuthlibCredentials({ server, busy, onSubmit }: {
  server: SignInServer
  busy: boolean
  onSubmit: (username: string, password: string) => void
}): ReactElement {
  const { t } = useTranslation()
  const id = useId()

  return (
    <form
      className="space-y-4"
      onSubmit={(event) => {
        event.preventDefault()
        const form = event.currentTarget
        const data = new FormData(form)
        const username = data.get('username')
        const password = data.get('password')
        if (typeof username === 'string' && username.trim() !== '' && typeof password === 'string' && password !== '') {
          const field = form.elements.namedItem('password')
          if (field instanceof HTMLInputElement) {
            field.value = ''
          }
          onSubmit(username.trim(), password)
        }
      }}
    >
      <div className="space-y-1.5">
        <label htmlFor={`${id}-name`} className="text-sm font-medium">
          {t('account.authlib.username', { name: server.name })}
        </label>
        <Input
          id={`${id}-name`}
          name="username"
          autoComplete="username"
          maxLength={254}
          spellCheck={false}
          autoCapitalize="none"
          disabled={busy}
          required
        />
      </div>
      <div className="space-y-1.5">
        <label htmlFor={`${id}-password`} className="text-sm font-medium">
          {t('account.authlib.password', { name: server.name })}
        </label>
        <Input
          id={`${id}-password`}
          name="password"
          type="password"
          autoComplete="off"
          maxLength={4096}
          disabled={busy}
          required
        />
      </div>
      <Button type="submit" disabled={busy}>{t('account.authlib.signIn')}</Button>
    </form>
  )
}
