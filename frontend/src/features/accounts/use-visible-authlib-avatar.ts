import type { RefObject } from 'react'
import { Service } from '@bindings/desktop'
import { useEffect, useRef, useState } from 'react'

export function useVisibleAuthlibAvatar(
  attemptId: number,
  profile?: { requestId: number, index: number },
  enabled = true,
): { targetRef: RefObject<HTMLSpanElement | null>, skin: string } {
  const requestId = profile?.requestId
  const index = profile?.index
  const targetRef = useRef<HTMLSpanElement>(null)
  const [skin, setSkin] = useState('')
  useEffect(() => {
    const element = targetRef.current
    if (!enabled || element === null || typeof IntersectionObserver === 'undefined') {
      return
    }
    let request: ReturnType<typeof Service.LoadSignInProfileAvatar> | undefined
    let active = true
    const observer = new IntersectionObserver((entries) => {
      if (!active || request !== undefined || !entries.some(entry => entry.intersectionRatio > 0)) {
        return
      }
      observer.disconnect()
      request = requestId === undefined || index === undefined
        ? Service.LoadSavedAuthlibAvatar(attemptId)
        : Service.LoadSignInProfileAvatar(attemptId, requestId, index)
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
    enabled,
    index,
    requestId,
  ])

  return { targetRef, skin }
}
