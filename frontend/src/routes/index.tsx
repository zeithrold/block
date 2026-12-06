import type { ReactElement } from 'react'
import { createFileRoute, redirect } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import { Service } from '../../bindings/github.com/zeithrold/block/internal/desktop'

export const Route = createFileRoute('/')({
  beforeLoad: async () => {
    const setup = await Service.Setup().catch(() => null)
    if (setup?.skipped !== true) {
      redirect({ to: '/setup', replace: true, throw: true })
    }
  },
  component: function HomePage(): ReactElement {
    const { t } = useTranslation()
    return (
      <section className="mx-auto w-full max-w-sm px-5 py-7">
        <h1 className="text-2xl leading-tight font-semibold tracking-tight">{t('home.title')}</h1>
      </section>
    )
  },
})
