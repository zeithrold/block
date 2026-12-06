import type { ReactElement } from 'react'
import { Service } from '@bindings/desktop'
import { UserRound } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'

export function AuthlibProfileAvatar({ attemptId, requestId, index }: {
  attemptId: number
  requestId: number
  index: number
}): ReactElement {
  const targetRef = useRef<HTMLSpanElement>(null)
  const [skin, setSkin] = useState('')
  useEffect(() => {
    const element = targetRef.current
    if (element === null || typeof IntersectionObserver === 'undefined') {
      return
    }
    let request: ReturnType<typeof Service.LoadSignInProfileAvatar> | undefined
    let active = true
    const observer = new IntersectionObserver((entries) => {
      if (!active || request !== undefined || !entries.some(entry => entry.intersectionRatio > 0)) {
        return
      }
      observer.disconnect()
      request = Service.LoadSignInProfileAvatar(attemptId, requestId, index)
      void request.then((avatar) => {
        if (active) {
          setSkin(avatar)
        }
      }, () => {})
    }, { root: element.closest('[data-wizard-scroll]'), threshold: 0.01 })
    observer.observe(element)
    return () => {
      active = false
      observer.disconnect()
      if (request !== undefined) {
        request.cancel().catch(() => {})
      }
    }
  }, [
    attemptId,
    requestId,
    index,
  ])

  return (
    <Avatar ref={targetRef} aria-hidden="true" className="overflow-hidden rounded-md after:rounded-md">
      {skin !== '' && (
        <AvatarImage
          src={`data:image/png;base64,${skin}`}
          alt=""
          className="rounded-none [image-rendering:pixelated]"
        />
      )}
      <AvatarFallback className="rounded-none"><UserRound className="size-4" /></AvatarFallback>
    </Avatar>
  )
}
