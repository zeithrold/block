import type { SignInStatus } from '@bindings/desktop'
import type { ReactElement } from 'react'
import type { useAccountAttempt } from './use-account-attempt'
import type { AuthlibStep } from './use-sign-in-status'
import { Service } from '@bindings/desktop'
import { useId, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Field, FieldContent, FieldLabel, FieldTitle } from '@/components/ui/field'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { WizardActions } from '@/components/wizard'
import { AuthlibCredentials } from './account-forms'
import { AuthlibProfileAvatar } from './authlib-profile-avatar'
import { SignInBusy } from './sign-in-busy'
import { SignInFailure } from './sign-in-failure'
import { AuthlibTrace } from './sign-in-trace'

type AuthlibProgressProps = Pick<
  ReturnType<typeof useAccountAttempt>,
  'status' | 'authlibStep' | 'busy' | 'run' | 'readFailed'
> & {
  id: number
}

export function AuthlibProgress(props: AuthlibProgressProps): ReactElement {
  const { id, status, authlibStep, busy, run, readFailed } = props
  const { state, requestId, profiles } = status
  const server = credentialsServer(status, authlibStep)
  const trace = <AuthlibTrace step={status.authlibStep} state="running" />
  if (server !== null) {
    return (
      <>
        {status.server === null && trace}
        <AuthlibCredentials
          key={id}
          requestId={requestId}
          server={server}
          username={status.authlibUsername}
          rejected={status.problem === 'authlib-credentials'}
          submitting={busy}
          onSubmit={(username, password) => {
            run(async () => await Service.SubmitSignInCredentials(id, requestId, username, password))
          }}
        />
      </>
    )
  }
  if (profiles !== null) {
    return (
      <AuthlibProfiles
        key={`${id}:${requestId}`}
        profiles={profiles}
        attemptId={id}
        requestId={requestId}
        busy={busy || readFailed}
        onSubmit={(index) => {
          run(async () => await Service.SelectSignInProfile(id, requestId, index))
        }}
      />
    )
  }
  return status.authlibStep > 0 && state !== 'cancelling'
    ? trace
    : <SignInBusy provider="authlib" state={state} verifying={false} />
}

function credentialsServer(status: SignInStatus, step: AuthlibStep | null) {
  if (status.state === 'running' && status.authlibStep < 3 && step?.kind === 'credentials') {
    return step.server
  }
  return status.server
}

function AuthlibProfiles({ profiles, attemptId, requestId, busy, onSubmit }: {
  profiles: string[]
  attemptId: number
  requestId: number
  busy: boolean
  onSubmit: (index: number) => void
}): ReactElement {
  const { t } = useTranslation()
  const id = useId()
  const [selected, setSelected] = useState<string | null>(null)

  return (
    <form
      id={id}
      onSubmit={(event) => {
        event.preventDefault()
        if (!busy && selected !== null) {
          onSubmit(Number(selected))
        }
      }}
    >
      <RadioGroup
        aria-label={t('account.authlib.profiles')}
        value={selected}
        disabled={busy}
        onValueChange={(value) => { setSelected(String(value)) }}
        required
      >
        {profiles.map((profile, index) => (
          // eslint-disable-next-line react/no-array-index-key -- Profile indices are stable for this engine request.
          <FieldLabel key={index} htmlFor={`${id}-${index}`}>
            <Field orientation="horizontal" className="has-[>[data-slot=field-content]]:items-center">
              <AuthlibProfileAvatar attemptId={attemptId} requestId={requestId} index={index} />
              <FieldContent>
                <FieldTitle>{profile}</FieldTitle>
              </FieldContent>
              <RadioGroupItem id={`${id}-${index}`} value={String(index)} className="mt-0!" />
            </Field>
          </FieldLabel>
        ))}
      </RadioGroup>
      <WizardActions primary={(
        <Button type="submit" form={id} disabled={busy || selected === null}>{t('common.continue')}</Button>
      )}
      />
    </form>
  )
}

export function AuthlibRetry({ attempt, step }: {
  attempt: ReturnType<typeof useAccountAttempt>
  step: AuthlibStep
}): ReactElement {
  const { t } = useTranslation()
  const { busy, request, start, status } = attempt
  if (busy) {
    return <SignInBusy provider="authlib" state={status.state} verifying={false} />
  }
  return (
    <>
      <AuthlibTrace step={status.authlibStep} state="failed" />
      <SignInFailure problem={status.problem === '' ? 'unknown' : status.problem} card />
      {request === null
        ? null
        : (
            <WizardActions primary={(
              <Button
                type="button"
                onClick={() => {
                  start('authlib', { server: request.server }, { kind: 'credentials', server: step.server })
                }}
              >
                {t('common.retry')}
              </Button>
            )}
            />
          )}
    </>
  )
}
