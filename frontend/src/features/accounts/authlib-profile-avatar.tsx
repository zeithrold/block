import type { ReactElement } from 'react'
import { UserRound } from 'lucide-react'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { useVisibleAuthlibAvatar } from './use-visible-authlib-avatar'

export function AuthlibProfileAvatar({ attemptId, requestId, index }: {
  attemptId: number
  requestId: number
  index: number
}): ReactElement {
  const { targetRef, skin } = useVisibleAuthlibAvatar(attemptId, { requestId, index })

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
