import type { SignInServer } from '@bindings/desktop'
import type { ReactElement, SubmitEvent } from 'react'
import { Eye, EyeOff } from 'lucide-react'
import { useId, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field'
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

export function AuthlibCredentials({ server, submitting, requestId, username, rejected, onSubmit }: {
  server: SignInServer
  requestId: number
  username: string
  rejected: boolean
  submitting: boolean
  onSubmit: (username: string, password: string) => void
}): ReactElement {
  const { t } = useTranslation()
  const id = useId()
  const busy = submitting || requestId === 0
  const errorId = rejected ? `${id}-error` : undefined
  const serverName = server.name === '' ? t('account.provider.authlib') : server.name

  return (
    <form
      id={`${id}-form`}
      onSubmit={(event) => { submitCredentials(event, onSubmit) }}
    >
      <FieldGroup>
        <Field data-disabled={busy} data-invalid={rejected}>
          <FieldLabel htmlFor={`${id}-name`}>{t('account.authlib.username', { name: serverName })}</FieldLabel>
          <Input
            id={`${id}-name`}
            name="username"
            defaultValue={username}
            aria-invalid={rejected}
            aria-describedby={errorId}
            autoComplete="username"
            maxLength={254}
            spellCheck={false}
            autoCapitalize="none"
            disabled={busy}
            required
          />
        </Field>
        <AuthlibPassword
          key={requestId}
          id={`${id}-password`}
          serverName={serverName}
          busy={busy}
          rejected={rejected}
          errorId={errorId}
        />
        {rejected && <FieldError id={errorId}>{t('failures.authlib-credentials.reason')}</FieldError>}
      </FieldGroup>
      <SubmitAction form={`${id}-form`} busy={busy} label={t('account.authlib.signIn')} />
    </form>
  )
}

function submitCredentials(
  event: SubmitEvent<HTMLFormElement>,
  onSubmit: (username: string, password: string) => void,
): void {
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
}

function AuthlibPassword({ id, serverName, busy, rejected, errorId }: {
  id: string
  serverName: string
  busy: boolean
  rejected: boolean
  errorId?: string
}): ReactElement {
  const { t } = useTranslation()
  const [visible, setVisible] = useState(false)
  const Icon = visible ? EyeOff : Eye
  const label = t(visible ? 'account.authlib.hidePassword' : 'account.authlib.showPassword')
  return (
    <Field data-disabled={busy} data-invalid={rejected}>
      <FieldLabel htmlFor={id}>{t('account.authlib.password', { name: serverName })}</FieldLabel>
      <InputGroup>
        <InputGroupInput
          id={id}
          name="password"
          aria-invalid={rejected}
          aria-describedby={errorId}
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
