import type { SignInRequest, SignInStatus } from '../../../bindings/github.com/zeithrold/block/internal/desktop'
import type { AuthorizationPrompt } from './use-sign-in-status'
import { useEffect, useRef, useState } from 'react'
import { Service } from '../../../bindings/github.com/zeithrold/block/internal/desktop'
import { useSignInStatus } from './use-sign-in-status'

type Attempt = {
  status: SignInStatus
  authorization: AuthorizationPrompt | null
  readFailed: boolean
  refresh: () => void
  id: number | null
  request: SignInRequest | null
  busy: boolean
  actionFailed: boolean
  start: (options: Partial<SignInRequest>) => void
  run: (operation: () => Promise<unknown>) => void
}

const pendingSignIn: SignInStatus = {
  state: 'running',
  problem: '',
  account: '',
  authorization: null,
  server: null,
  profiles: null,
  requestId: 0,
  canCancel: true,
  verifying: false,
}

export function useAccountAttempt(provider: string): Attempt {
  const [id, setId] = useState<number | null>(null)
  const [request, setRequest] = useState<SignInRequest | null>(null)
  const [action, setAction] = useState<'idle' | 'pending' | 'failed'>('idle')
  const workingRef = useRef(false)
  const openRef = useRef(true)
  const taskRef = useRef<number | null>(null)
  const { view, refresh } = useSignInStatus(id)

  useEffect(() => {
    openRef.current = true
    return () => {
      openRef.current = false
      if (taskRef.current !== null) {
        void Service.CancelSignIn(taskRef.current).catch(() => {})
      }
    }
  }, [])

  const run = (operation: () => Promise<unknown>) => {
    if (workingRef.current) {
      return
    }
    workingRef.current = true
    setAction('pending')
    const complete = (result: 'idle' | 'failed') => {
      workingRef.current = false
      if (openRef.current) {
        setAction(result)
        refresh()
      }
    }
    void operation().then(() => complete('idle'), () => complete('failed'))
  }

  const start = (options: Partial<SignInRequest>) => {
    const next = { deviceCode: false, server: '', name: '', ...options, provider }
    run(async () => {
      setRequest(next)
      setId(null)
      const nextId = await Service.StartSignIn(next)
      if (!openRef.current) {
        await Service.CancelSignIn(nextId)
        return
      }
      taskRef.current = nextId
      setId(nextId)
    })
  }

  return {
    id,
    request,
    busy: action === 'pending',
    actionFailed: action === 'failed',
    status: view?.status ?? pendingSignIn,
    authorization: view?.authorization ?? null,
    readFailed: view?.failed === true,
    refresh,
    run,
    start,
  }
}
