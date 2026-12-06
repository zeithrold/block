import type { ReactElement } from 'react'
import { ArrowDownToLine, Link2 } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'

const maxAddressLength = 2048

function droppedAddress(transfer: DataTransfer): string | null {
  if (transfer.types.includes('Files')) {
    return null
  }
  const links = transfer.getData('text/uri-list').split(/\r?\n/).map(line => line.trim())
  const address = links.find(line => line !== '' && !line.startsWith('#')) ?? transfer.getData('text/plain').trim()
  if (address.length > maxAddressLength || !/^[^\s?#\\]+$/u.test(address)) {
    return null
  }
  try {
    const url = new URL(address.includes('://') ? address : `https://${address}`)
    return url.protocol === 'https:' && url.username === '' && url.password === '' ? address : null
  }
  catch {
    return null
  }
}

export function AuthlibServerField({ id, value, disabled }: {
  id: string
  value: string
  disabled: boolean
}): ReactElement {
  const { t } = useTranslation()
  const [address, setAddress] = useState(value)
  const [rejected, setRejected] = useState(false)

  return (
    <Field data-disabled={disabled}>
      <FieldLabel htmlFor={id}>{t('account.authlib.server')}</FieldLabel>
      <Input
        id={id}
        name="value"
        value={address}
        placeholder="https://skin.example.net/api/yggdrasil/"
        maxLength={maxAddressLength}
        aria-describedby={`${id}-hint ${id}-drop`}
        spellCheck={false}
        autoCapitalize="none"
        inputMode="url"
        disabled={disabled}
        required
        onChange={(event) => {
          setAddress(event.currentTarget.value)
          setRejected(false)
        }}
      />
      <FieldDescription id={`${id}-hint`}>{t('account.authlib.serverHint')}</FieldDescription>
      <ServerLinkDropZone
        id={`${id}-drop`}
        disabled={disabled}
        onAddress={(dropped) => {
          setRejected(dropped === null)
          if (dropped !== null) {
            setAddress(dropped)
          }
        }}
      />
      {rejected && <FieldError>{t('account.authlib.dropServerError')}</FieldError>}
    </Field>
  )
}

function ServerLinkDropZone({ id, disabled, onAddress }: {
  id: string
  disabled: boolean
  onAddress: (address: string | null) => void
}): ReactElement {
  const { t } = useTranslation()
  const [dragging, setDragging] = useState(false)
  const active = dragging && !disabled
  const Icon = active ? ArrowDownToLine : Link2
  return (
    <div
      id={id}
      data-dragging={active}
      className="flex flex-col items-center gap-1 rounded-xl border border-dashed px-3 py-3 text-center text-sm
        text-muted-foreground data-[dragging=true]:border-solid data-[dragging=true]:border-primary
        data-[dragging=true]:bg-primary/10 data-[dragging=true]:text-foreground
        data-[dragging=true]:ring-2 data-[dragging=true]:ring-primary/25"
      onDragOver={(event) => {
        event.preventDefault()
        const acceptsText = event.dataTransfer.types.some(type => type === 'text/plain' || type === 'text/uri-list')
        const acceptsDrop = !disabled && acceptsText && !event.dataTransfer.types.includes('Files')
        event.dataTransfer.dropEffect = acceptsDrop ? 'copy' : 'none'
        setDragging(acceptsDrop)
      }}
      onDragLeave={() => { setDragging(false) }}
      onDrop={(event) => {
        event.preventDefault()
        setDragging(false)
        if (!disabled) {
          onAddress(droppedAddress(event.dataTransfer))
        }
      }}
    >
      <span className="pointer-events-none flex items-center gap-2">
        <Icon className="size-4 shrink-0" aria-hidden="true" />
        {t(active ? 'account.authlib.releaseServer' : 'account.authlib.dropServer')}
      </span>
      <span className="pointer-events-none text-xs text-muted-foreground">
        {t('account.authlib.dropServerDescription')}
      </span>
    </div>
  )
}
