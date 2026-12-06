import type { PropsWithChildren, ReactElement } from 'react'
import type { AuthorizationPrompt } from './use-sign-in-status'
import { Service } from '@bindings/desktop'
import { Browser, Clipboard } from '@wailsio/runtime'
import { Check, CircleAlert, ClipboardCopy, ExternalLink, Monitor, Smartphone } from 'lucide-react'
import { useCallback, useEffect, useId, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { ActionMenuList } from '@/components/action-menu-list'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { toast } from '@/components/ui/toast'
import { SignInStatusLine } from './sign-in-busy'

function PromptError({ children }: PropsWithChildren): ReactElement {
  return (
    <Alert variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{children}</AlertDescription>
    </Alert>
  )
}

function useCopy(value: string) {
  const [result, setResult] = useState<'copied' | 'failed' | null>(null)
  const copy = () => {
    void Clipboard.SetText(value).then(() => {
      setResult('copied')
    }, () => {
      setResult('failed')
    })
  }
  return { result, copy }
}

function CopyField({ value, kind, children }: PropsWithChildren<{
  value: string
  kind: 'code' | 'link'
}>): ReactElement {
  const { t } = useTranslation()
  const id = useId()
  const { result, copy } = useCopy(value)
  const code = kind === 'code'
  const copyLabel = code ? 'account.microsoft.copyCode' : 'account.microsoft.copyLink'
  const copiedLabel = code ? 'common.copied' : 'account.microsoft.linkCopied'
  const inputStyle = code
    ? 'h-10 bg-background font-mono text-xl font-semibold tracking-wider md:text-xl'
    : 'h-10 bg-background'
  const label = t(result === 'copied' ? copiedLabel : copyLabel)
  const CopyIcon = result === 'copied' ? Check : ClipboardCopy

  return (
    <div className="flex flex-col gap-2">
      <label htmlFor={id} className="text-xs font-medium text-muted-foreground">
        {t(code ? 'account.microsoft.code' : 'account.microsoft.link')}
      </label>
      <div className="flex items-center gap-2">
        <Input
          id={id}
          value={value}
          className={inputStyle}
          data-wizard-sensitive
          readOnly
          spellCheck={false}
          onFocus={event => event.currentTarget.select()}
          onClick={event => event.currentTarget.select()}
        />
        <Button
          type="button"
          variant="outline"
          size="icon-lg"
          aria-label={label}
          title={label}
          onClick={copy}
        >
          <CopyIcon aria-hidden="true" />
        </Button>
      </div>
      {result === 'failed'
        ? <PromptError>{t('account.microsoft.copyError')}</PromptError>
        : null}
      {children}
    </div>
  )
}

function useBrowserHandoff(id: number, { url, userCode, requestId }: AuthorizationPrompt) {
  const { t } = useTranslation()
  const acknowledgementRef = useRef<Promise<void> | null>(null)
  const [revision, setRevision] = useState(0)
  const [handoffError, setHandoffError] = useState(false)
  const open = useCallback(() => {
    const notification = 'microsoft-browser-open'
    void Browser.OpenURL(url).then(() => {
      toast.close(notification)
    }, () => {
      const problem = userCode === '' ? 'account.microsoft.browserError' : 'account.microsoft.deviceBrowserError'
      toast.add({ id: notification, title: t(problem), type: 'error' })
    })
  }, [
    t,
    url,
    userCode,
  ])

  useEffect(() => {
    // Reuse the request across Strict Mode's effect cleanup and setup.
    const request = acknowledgementRef.current ??= Service.AcknowledgeSignIn(id, requestId)
    let active = true
    void request.then(() => {
      if (active && userCode === '') {
        open()
      }
    }, () => {
      if (active) {
        setHandoffError(true)
      }
    })
    return () => {
      active = false
    }
  }, [
    id,
    requestId,
    userCode,
    revision,
    open,
  ])

  return {
    handoffError,
    open,
    retry: () => {
      acknowledgementRef.current = null
      setHandoffError(false)
      setRevision(value => value + 1)
    },
  }
}

function HandoffError({ retry, busy }: { retry: () => void, busy: boolean }): ReactElement {
  const { t } = useTranslation()
  return (
    <PromptError>
      <p>{t('account.microsoft.handoffError')}</p>
      <Button type="button" size="sm" variant="outline" onClick={retry} disabled={busy}>
        {t('common.retry')}
      </Button>
    </PromptError>
  )
}

export function MicrosoftPrompt({ id, prompt, busy, switchMethod }: {
  id: number
  prompt: AuthorizationPrompt
  busy: boolean
  switchMethod: (deviceCode: boolean) => void
}): ReactElement {
  const { t } = useTranslation()
  const device = prompt.userCode !== ''
  const { handoffError, open, retry } = useBrowserHandoff(id, prompt)
  const status = handoffError
    ? { label: t('account.microsoft.paused'), status: 'pending' as const }
    : { label: t('account.microsoft.waiting'), status: 'running' as const }
  const rows = [
    {
      id: 'open-browser',
      title: t(device ? 'account.microsoft.openDevicePage' : 'account.microsoft.reopen'),
      description: device ? prompt.url : t('account.microsoft.reopenDescription'),
      icon: <ExternalLink />,
      external: true,
      disabled: busy,
      onSelect: open,
    },
    {
      id: 'switch-method',
      title: t(device ? 'account.microsoft.switchToBrowser' : 'account.microsoft.switchToDevice'),
      description: device
        ? t('account.microsoft.switchToBrowserDescription')
        : t('account.microsoft.switchToDeviceDescription'),
      icon: device ? <Monitor /> : <Smartphone />,
      disabled: busy,
      onSelect: () => { switchMethod(!device) },
    },
  ]
  return (
    <>
      <SignInStatusLine {...status} />
      <CopyField kind={device ? 'code' : 'link'} value={device ? prompt.userCode : prompt.url}>
        {handoffError ? <HandoffError retry={retry} busy={busy} /> : null}
      </CopyField>
      <ActionMenuList rows={rows} />
    </>
  )
}
