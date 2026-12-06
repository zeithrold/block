import type { PropsWithChildren, ReactElement } from 'react'
import { Component, createRef } from 'react'

type WizardMotionProps = PropsWithChildren<{
  axis: 'vertical' | 'horizontal'
  scene: number | null
  onExitComplete?: () => void
}>

type Pose = { transform: string, opacity: string }
type MotionTiming = { duration: number, delay?: number, remove?: boolean, onFinish?: () => void }

type PanelPose = {
  pose: Pose
  body: Pose
}

type PanelSnapshot = PanelPose & {
  element: HTMLDivElement
  scroll: { top: number, left: number }[]
}

const ease = 'cubic-bezier(0.16, 1, 0.3, 1)'
const settled: Pose = { transform: 'none', opacity: '1' }

function poseOf(element: Element): Pose {
  const { transform, opacity } = getComputedStyle(element)
  return { transform, opacity }
}

function panelPose(panel: Element): PanelPose {
  const body = panel.firstElementChild
  return { pose: poseOf(panel), body: body === null ? settled : poseOf(body) }
}

function scrollRegions(element: HTMLElement) {
  return [
    element,
    ...element.querySelectorAll<HTMLElement>('[data-wizard-scroll]'),
  ]
}

function freezeNestedPanels(panel: HTMLElement, copy: HTMLElement): PanelSnapshot['scroll'] {
  const copies = scrollRegions(copy)
  return scrollRegions(panel).map((region, index) => {
    const replica = copies[index]
    // A vertical exit may capture a horizontal transition that is still playing.
    if (region !== panel && replica !== undefined && region.getAnimations().length > 0) {
      Object.assign(replica.style, poseOf(region))
    }
    return { top: region.scrollTop, left: region.scrollLeft }
  })
}

function capturePanel(panel: HTMLDivElement): PanelSnapshot | null {
  const element = panel.cloneNode(true)
  if (!(element instanceof HTMLDivElement)) {
    return null
  }
  const sensitiveSelector = 'input[type="password"], input[data-wizard-sensitive]'
  const sensitiveInputs = element.querySelectorAll<HTMLInputElement>(sensitiveSelector)
  for (const input of sensitiveInputs) {
    input.value = ''
    input.removeAttribute('value')
  }
  for (const node of element.querySelectorAll('[id]')) {
    node.removeAttribute('id')
  }
  return {
    element,
    ...panelPose(panel),
    scroll: freezeNestedPanels(panel, element),
  }
}

/** Captures the outgoing panel before React applies the next scene. */
export class WizardMotion extends Component<WizardMotionProps, object, PanelSnapshot | null> {
  private readonly panelRef = createRef<HTMLDivElement>()
  private readonly outgoingRef = createRef<HTMLDivElement>()
  private readonly animations = new Set<Animation>()
  private readonly motionPreference = window.matchMedia('(prefers-reduced-motion: reduce)')
  private exiting = false

  componentDidMount(): void {
    this.motionPreference.addEventListener('change', this.onMotionPreference)
    if (this.props.axis === 'vertical' && this.props.scene !== null && !this.motionPreference.matches) {
      this.animateVertical(null)
    }
  }

  getSnapshotBeforeUpdate(previous: WizardMotionProps): PanelSnapshot | null {
    const panel = this.panelRef.current
    const changed = previous.scene !== this.props.scene
    if (!changed || previous.scene === null || this.motionPreference.matches || panel === null) {
      return null
    }
    return capturePanel(this.props.axis === 'horizontal' ? this.visibleHorizontalPanel(panel) : panel)
  }

  componentDidUpdate(previous: WizardMotionProps, _state: object, snapshot: PanelSnapshot | null): void {
    const { axis, scene } = this.props
    if (previous.scene === scene) {
      return
    }
    if (axis === 'vertical') {
      this.transitionVertical(snapshot)
      return
    }
    this.clearAnimations()
    if (this.panelRef.current !== null) {
      this.panelRef.current.scrollTop = 0
    }
    if (!this.motionPreference.matches && previous.scene !== null && scene !== null && snapshot !== null) {
      this.animateHorizontal(snapshot, Math.sign(scene - previous.scene))
    }
  }

  componentWillUnmount(): void {
    this.motionPreference.removeEventListener('change', this.onMotionPreference)
    this.clearAnimations()
  }

  private readonly onMotionPreference = () => {
    if (this.motionPreference.matches) {
      this.clearAnimations()
      this.completeExit()
    }
  }

  private visibleHorizontalPanel(panel: HTMLDivElement): HTMLDivElement {
    const outgoing = this.outgoingRef.current?.firstElementChild
    // A rapid reversal starts with the layer that is still most visible.
    if (outgoing instanceof HTMLDivElement && Number(poseOf(outgoing).opacity) > Number(poseOf(panel).opacity)) {
      return outgoing
    }
    return panel
  }

  private clearAnimations(): void {
    for (const animation of this.animations) {
      animation.cancel()
    }
    this.animations.clear()
    this.outgoingRef.current?.replaceChildren()
  }

  private play(element: Element, frames: Pose[], timing: MotionTiming): void {
    const { duration, delay = 0, remove = false, onFinish } = timing
    const animation = element.animate(frames, { duration, delay, easing: ease, fill: 'both' })
    this.animations.add(animation)
    void animation.finished.then(() => {
      if (this.animations.delete(animation)) {
        if (remove) {
          element.remove()
        }
        animation.cancel()
        onFinish?.()
      }
    }, () => {
      this.animations.delete(animation)
    })
  }

  private showOutgoing(snapshot: PanelSnapshot): void {
    this.outgoingRef.current?.append(snapshot.element)
    scrollRegions(snapshot.element).forEach((region, index) => {
      const offset = snapshot.scroll[index]
      if (offset !== undefined) {
        region.scrollTop = offset.top
        region.scrollLeft = offset.left
      }
    })
  }

  private transitionVertical(snapshot: PanelSnapshot | null): void {
    const exiting = this.outgoingRef.current?.firstElementChild ?? null
    const resume = exiting === null ? undefined : panelPose(exiting)
    this.clearAnimations()
    this.exiting = this.props.scene === null
    if (this.exiting && (snapshot === null || this.motionPreference.matches)) {
      this.completeExit()
      return
    }
    if (!this.motionPreference.matches) {
      this.animateVertical(snapshot, resume)
    }
  }

  private readonly completeExit = () => {
    if (this.exiting) {
      this.exiting = false
      this.props.onExitComplete?.()
    }
  }

  private animateVertical(snapshot: PanelSnapshot | null, resume?: PanelPose): void {
    const lowered = { transform: 'translateY(100%)', opacity: '1' }
    const faded = { transform: 'translateY(12px)', opacity: '0' }
    if (snapshot !== null) {
      const { element, pose, body } = snapshot
      this.showOutgoing(snapshot)
      this.play(element, [pose, lowered], { duration: 300, remove: true, onFinish: this.completeExit })
      const content = element.firstElementChild
      if (content instanceof HTMLElement) {
        content.style.opacity = faded.opacity
        content.style.transform = faded.transform
        this.play(content, [body, faded], { duration: 180 })
      }
      return
    }
    const panel = this.panelRef.current
    if (panel !== null) {
      this.play(panel, [
        resume?.pose ?? lowered,
        settled,
      ], { duration: 300 })
      if (panel.firstElementChild !== null) {
        this.play(panel.firstElementChild, [
          resume?.body ?? faded,
          settled,
        ], {
          duration: 180,
          delay: resume === undefined ? 95 : 0,
        })
      }
    }
  }

  private animateHorizontal(snapshot: PanelSnapshot, direction: number): void {
    const panel = this.panelRef.current
    if (panel === null) {
      return
    }
    const { element, pose } = snapshot
    this.showOutgoing(snapshot)
    const exit = { transform: `translateX(${-direction * 20}px)`, opacity: '0' }
    const enter = { transform: `translateX(${direction * 20}px)`, opacity: '0' }
    this.play(element, [pose, exit], { duration: 180, remove: true })
    this.play(panel, [enter, settled], { duration: 180 })
  }

  render(): ReactElement {
    const { axis, scene, children } = this.props
    const vertical = axis === 'vertical'
    const open = scene !== null
    const bounds = vertical ? 'absolute inset-0' : 'relative size-full'
    const panel = vertical ? 'absolute inset-0 bg-background' : 'relative size-full overflow-auto'
    const visibility = open ? '' : 'pointer-events-none'

    return (
      <div data-wizard-motion={axis} className={`${bounds} isolate overflow-hidden ${visibility}`}>
        <div ref={this.outgoingRef} className="pointer-events-none absolute inset-0" aria-hidden="true" inert />
        <div ref={this.panelRef} className={panel} hidden={!open} data-wizard-scroll={vertical ? undefined : ''}>
          {vertical ? <div className="size-full">{children}</div> : children}
        </div>
      </div>
    )
  }
}
