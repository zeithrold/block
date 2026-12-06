import type { SignInAuthorization, SignInStatus } from '../../../bindings/github.com/zeithrold/block/internal/desktop'
import { Events } from '@wailsio/runtime'
import { useEffect, useState } from 'react'
import { Service } from '../../../bindings/github.com/zeithrold/block/internal/desktop'

export type AuthorizationPrompt = SignInAuthorization & { requestId: number }

type SignInView = {
  id: number
  status: SignInStatus | null
  authorization: AuthorizationPrompt | null
  failed: boolean
}

export function useSignInStatus(id: number | null): {
  view: SignInView | null
  refresh: () => void
} {
  const [view, setView] = useState<SignInView | null>(null)
  const [revision, setRevision] = useState(0)

  useEffect(() => {
    if (id === null) {
      return
    }
    let current = true
    let reading = false
    let pending = false
    const refresh = () => {
      pending = true
      if (reading || !current) {
        return
      }
      reading = true
      pending = false
      const receive = (status: SignInStatus | null) => {
        if (current) {
          setView(previous => updateView(id, status, previous))
        }
        reading = false
        if (pending) {
          refresh()
        }
      }
      void Service.SignIn(id).then(receive, () => {
        receive(null)
      })
    }
    const stop = Events.On('block:tasks-changed', refresh)
    refresh()
    return () => {
      current = false
      stop()
    }
  }, [id, revision])

  return {
    view: view?.id === id ? view : null,
    refresh: () => { setRevision(value => value + 1) },
  }
}

function updateView(id: number, status: SignInStatus | null, previous: SignInView | null): SignInView {
  const last = previous?.id === id ? previous : { status: null, authorization: null }
  if (status === null) {
    return { id, status: last.status, authorization: last.authorization, failed: true }
  }
  let authorization = last.authorization
  if (status.authorization !== null) {
    authorization = { ...status.authorization, requestId: status.requestId }
  }
  if (!status.canCancel || status.verifying) {
    authorization = null
  }
  return { id, status, authorization, failed: false }
}
