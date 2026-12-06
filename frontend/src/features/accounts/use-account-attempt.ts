import type { SignInRequest, SignInStatus } from '@bindings/desktop'
import type { AuthlibStep, AuthorizationPrompt } from './use-sign-in-status'
import { Service } from '@bindings/desktop'
import { useEffect, useEffectEvent, useRef, useState } from 'react'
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
  switchMicrosoftMethod: (deviceCode: boolean) => void
  reset: () => void
  run: (operation: () => Promise<unknown>) => void
}

const pendingSignIn: SignInStatus = {
  microsoftStep: 0,
  authlibStep: 0,
  state: 'running',
  problem: '',
  authlibUsername: '',
  account: '',
  avatar: '',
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
  const lifetimeRef = useAttemptLifetime()
  const currentStep = lastStart?.initialStep ?? null
  const { view, refresh } = useSignInStatus(id, currentStep)
  const current = view ?? { status: null, authorization: null, authlibStep: currentStep, failed: false }
  const status = current.status ?? pendingSignIn
  const { action, setAction, run } = useAttemptAction(lifetimeRef, refresh)
  const busy = action === 'pending'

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

  const { restarting, switchMethod } = useMicrosoftMethodSwitch(id, status.state, busy, { run, start })

  return {
    id,
    request: lastStart?.request ?? null,
    busy: busy || restarting,
    actionFailed: action === 'failed',
    status,
    authorization: current.authorization,
    authlibStep: current.authlibStep,
    readFailed: current.failed,
    refresh,
    run,
    reset,
    start,
    switchMicrosoftMethod: switchMethod,
  }
}

function useAttemptAction(lifetime: ReturnType<typeof useAttemptLifetime>, refresh: () => void) {
  const [action, setAction] = useState<'idle' | 'pending' | 'failed'>('idle')
  const workingRef = useRef(false)
  const run = (operation: () => Promise<unknown>) => {
    if (workingRef.current) {
      return
    }
    workingRef.current = true
    setAction('pending')
    const complete = (result: 'idle' | 'failed') => {
      workingRef.current = false
      if (lifetime.current.open) {
        setAction(result)
        refresh()
      }
    }
    void operation().then(() => complete('idle'), () => complete('failed'))
  }
  return { action, setAction, run }
}

function useMicrosoftMethodSwitch(
  id: number | null,
  state: string,
  busy: boolean,
  { run, start }: Pick<Attempt, 'run' | 'start'>,
) {
  const [next, setNext] = useState<{ from: number, deviceCode: boolean } | null>(null)
  const restarting = next !== null && next.from === id && state === 'cancelled'
  const restart = useEffectEvent((deviceCode: boolean) => {
    start('microsoft', { deviceCode })
  })

  useEffect(() => {
    if (restarting && !busy) {
      restart(next.deviceCode)
    }
  }, [
    restarting,
    busy,
    next,
  ])

  return {
    restarting,
    switchMethod: (deviceCode: boolean) => {
      if (id !== null) {
        run(async () => {
          if (await Service.CancelSignIn(id)) {
            setNext({ from: id, deviceCode })
          }
        })
      }
    },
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
