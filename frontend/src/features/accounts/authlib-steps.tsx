import type { ReactElement } from 'react'
import type { useAccountAttempt } from './use-account-attempt'
import type { AuthlibStep } from './use-sign-in-status'
import { useId, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Field, FieldLabel } from '@/components/ui/field'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { WizardActions } from '@/components/wizard'
import { SignInBusy } from './sign-in-busy'
import { SignInFailure } from './sign-in-failure'

export function AuthlibProfiles({ profiles, busy, onSubmit }: {
  profiles: string[]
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
            <Field orientation="horizontal">
              <RadioGroupItem id={`${id}-${index}`} value={String(index)} />
              <span>{profile}</span>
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
