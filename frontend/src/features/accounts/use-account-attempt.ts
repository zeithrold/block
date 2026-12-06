import type { SignInRequest, SignInStatus } from '../../../bindings/github.com/zeithrold/block/internal/desktop'
import type { AuthlibStep, AuthorizationPrompt } from './use-sign-in-status'
import { useEffect, useRef, useState } from 'react'
import { Service } from '../../../bindings/github.com/zeithrold/block/internal/desktop'
import { useSignInStatus } from './use-sign-in-status'

type Attempt = {
  status: SignInStatus
  authorization: AuthorizationPrompt | null
  authlibStep: AuthlibStep | null
  readFailed: boolean
  refresh: () => void
  id: number | null
  request: SignInRequest | null
  busy: boolean
  actionFailed: boolean
  start: (provider: string, options: Partial<SignInRequest>, initialStep?: AuthlibStep | null) => void
  reset: () => void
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

export function useAccountAttempt(): Attempt {
  const [id, setId] = useState<number | null>(null)
  const [lastStart, setLastStart] = useState<{ request: SignInRequest, initialStep: AuthlibStep | null } | null>(null)
  const [action, setAction] = useState<'idle' | 'pending' | 'failed'>('idle')
  const workingRef = useRef(false)
  const lifetimeRef = useAttemptLifetime()
  const currentStep = lastStart?.initialStep ?? null
  const { view, refresh } = useSignInStatus(id, currentStep)
  const current = view ?? { status: null, authorization: null, authlibStep: currentStep, failed: false }

  const run = (operation: () => Promise<unknown>) => {
    if (workingRef.current) {
      return
    }
    workingRef.current = true
    setAction('pending')
    const complete = (result: 'idle' | 'failed') => {
      workingRef.current = false
      if (lifetimeRef.current.open) {
        setAction(result)
        refresh()
      }
    }
    void operation().then(() => complete('idle'), () => complete('failed'))
  }

  const reset = () => {
    setId(null)
    setLastStart(null)
    setAction('idle')
    lifetimeRef.current.id = null
  }

  const start = (provider: string, options: Partial<SignInRequest>, initialStep: AuthlibStep | null = null) => {
    const request = { deviceCode: false, server: '', name: '', ...options, provider }
    run(async () => {
      setLastStart({ request, initialStep })
      setId(null)
      const nextId = await Service.StartSignIn(request)
      if (!lifetimeRef.current.open) {
        await Service.CancelSignIn(nextId)
        return
      }
      lifetimeRef.current.id = nextId
      setId(nextId)
    })
  }

  return {
    id,
    request: lastStart?.request ?? null,
    busy: action === 'pending',
    actionFailed: action === 'failed',
    status: current.status ?? pendingSignIn,
    authorization: current.authorization,
    authlibStep: current.authlibStep,
    readFailed: current.failed,
    refresh,
    run,
    reset,
    start,
  }
}

function useAttemptLifetime() {
  const lifetimeRef = useRef<{ open: boolean, id: number | null }>({ open: true, id: null })
  useEffect(() => {
    const lifetime = lifetimeRef.current
    lifetime.open = true
    return () => {
      lifetime.open = false
      if (lifetime.id !== null) {
        void Service.CancelSignIn(lifetime.id).catch(() => {})
      }
    }
  }, [])
  return lifetimeRef
}
