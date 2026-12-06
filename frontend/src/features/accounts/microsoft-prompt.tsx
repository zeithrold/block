import type { ReactElement } from 'react'
import type { AuthorizationPrompt } from './use-sign-in-status'
import { Browser, Clipboard } from '@wailsio/runtime'
import { Copy, ExternalLink } from 'lucide-react'
import { useEffect, useId, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Service } from '../../../bindings/github.com/zeithrold/block/internal/desktop'

function CopyField({ label, value }: { label: string, value: string }): ReactElement {
  const { t } = useTranslation()
  const id = useId()
  const [copy, setCopy] = useState<'copied' | 'failed' | null>(null)
  const copyText = () => {
    void Clipboard.SetText(value).then(() => {
      setCopy('copied')
    }, () => {
      setCopy('failed')
    })
  }
  return (
    <div className="space-y-1.5">
      <label htmlFor={id} className="text-sm font-medium">{label}</label>
      <div className="flex gap-2">
        <Input
          id={id}
          value={value}
          data-wizard-sensitive
          readOnly
          spellCheck={false}
          onFocus={event => event.currentTarget.select()}
        />
        <Button type="button" variant="outline" onClick={copyText}>
          <Copy aria-hidden="true" />
          {t(copy === 'copied' ? 'common.copied' : 'common.copy')}
        </Button>
      </div>
      {copy === 'failed'
        ? <p role="alert" className="text-xs text-destructive">{t('account.microsoft.copyError')}</p>
        : null}
    </div>
  )
}

export function MicrosoftPrompt({ id, prompt }: { id: number, prompt: AuthorizationPrompt }): ReactElement {
  const { t } = useTranslation()
  const { url, userCode, requestId } = prompt
  const openedRef = useRef(false)
  const [browserError, setBrowserError] = useState(false)
  const open = () => {
    void Browser.OpenURL(url).then(() => {
      setBrowserError(false)
    }, () => {
      setBrowserError(true)
    })
  }

  useEffect(() => {
    if (openedRef.current) {
      return
    }
    openedRef.current = true
    // The link is rendered before sign-in resumes. It remains available even
    // if the OS cannot open the browser.
    void Service.AcknowledgeSignIn(id, requestId).then(() => {
      void Browser.OpenURL(url).catch(() => {
        setBrowserError(true)
      })
    }, () => {
      // The task reports expiration or cancellation independently of this call.
    })
  }, [
    id,
    requestId,
    url,
  ])

  const instructions = userCode === ''
    ? 'account.microsoft.browserInstructions'
    : 'account.microsoft.deviceInstructions'
  return (
    <div className="space-y-4">
      <p className="text-sm text-muted-foreground">{t(instructions)}</p>
      {userCode === '' ? null : <CopyField label={t('account.microsoft.code')} value={userCode} />}
      <CopyField label={t('account.microsoft.link')} value={url} />
      <Button type="button" variant="outline" onClick={open}>
        <ExternalLink aria-hidden="true" />
        {t('account.microsoft.open')}
      </Button>
      {browserError
        ? <p role="alert" className="text-sm text-destructive">{t('account.microsoft.browserError')}</p>
        : null}
      <p role="status" className="text-sm text-muted-foreground">{t('account.microsoft.waiting')}</p>
    </div>
  )
}
