import type { SignInServer } from '@bindings/desktop'
import type { ReactElement } from 'react'
import { Eye, EyeOff } from 'lucide-react'
import { useId, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Field, FieldDescription, FieldGroup, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group'
import { WizardActions } from '@/components/wizard'
import { AuthlibServerField } from './authlib-server-field'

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
      id={`${id}-form`}
      onSubmit={(event) => {
        event.preventDefault()
        const input = new FormData(event.currentTarget).get('value')
        if (typeof input === 'string' && input.trim() !== '') {
          onSubmit(input.trim())
        }
      }}
    >
      <FieldGroup>
        {offline
          ? (
              <Field data-disabled={busy}>
                <FieldLabel htmlFor={id}>{t('account.offline.name')}</FieldLabel>
                <Input
                  id={id}
                  name="value"
                  defaultValue={value}
                  pattern="[A-Za-z0-9_]{1,16}"
                  maxLength={16}
                  aria-describedby={`${id}-hint`}
                  spellCheck={false}
                  autoCapitalize="none"
                  disabled={busy}
                  required
                />
                <FieldDescription id={`${id}-hint`}>{t('account.offline.hint')}</FieldDescription>
              </Field>
            )
          : <AuthlibServerField id={id} value={value} disabled={busy} />}
      </FieldGroup>
      <SubmitAction form={`${id}-form`} busy={busy} label={t(offline ? 'account.offline.add' : 'common.continue')} />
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
  const serverName = server.name === '' ? t('account.provider.authlib') : server.name

  return (
    <form
      id={`${id}-form`}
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
      <FieldGroup>
        <Field data-disabled={busy}>
          <FieldLabel htmlFor={`${id}-name`}>{t('account.authlib.username', { name: serverName })}</FieldLabel>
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
        </Field>
        <AuthlibPassword id={`${id}-password`} serverName={serverName} busy={busy} />
      </FieldGroup>
      <SubmitAction form={`${id}-form`} busy={busy} label={t('account.authlib.signIn')} />
    </form>
  )
}

function AuthlibPassword({ id, serverName, busy }: { id: string, serverName: string, busy: boolean }): ReactElement {
  const { t } = useTranslation()
  const [visible, setVisible] = useState(false)
  const Icon = visible ? EyeOff : Eye
  const label = t(visible ? 'account.authlib.hidePassword' : 'account.authlib.showPassword')
  return (
    <Field data-disabled={busy}>
      <FieldLabel htmlFor={id}>{t('account.authlib.password', { name: serverName })}</FieldLabel>
      <InputGroup>
        <InputGroupInput
          id={id}
          name="password"
          type={visible && !busy ? 'text' : 'password'}
          autoComplete="off"
          maxLength={4096}
          data-wizard-sensitive
          disabled={busy}
          required
        />
        <InputGroupAddon align="inline-end">
          <InputGroupButton
            size="icon-xs"
            aria-label={label}
            title={label}
            disabled={busy}
            onClick={() => { setVisible(value => !value) }}
          >
            <Icon aria-hidden="true" />
          </InputGroupButton>
        </InputGroupAddon>
      </InputGroup>
    </Field>
  )
}

function SubmitAction({ form, busy, label }: { form: string, busy: boolean, label: string }): ReactElement {
  return <WizardActions primary={<Button type="submit" form={form} disabled={busy}>{label}</Button>} />
}
