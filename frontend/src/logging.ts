import type { LogRecord } from '@logtape/logtape'
import { configureSync, getConsoleSink, getLogger } from '@logtape/logtape'
import { Service } from '../bindings/github.com/zeithrold/block/internal/desktop'

const category = ['block', 'frontend']
const consoleSink = getConsoleSink()

function writeDesktopLog(record: LogRecord) {
  const { level, properties } = record
  const { event, operation, taskId } = properties
  if (typeof event !== 'string') {
    return
  }

  void Service.ReportFrontendLog({
    level,
    event,
    operation: typeof operation === 'string' ? operation : undefined,
    taskId: typeof taskId === 'number' && Number.isSafeInteger(taskId) && taskId > 0 ? taskId : undefined,
  }).catch(() => {
    // The WebView can encounter an error before the Wails bridge is ready.
    // Swallow the rejected report so it does not trigger another global error.
  })
}

configureSync({
  sinks: {
    frontend: import.meta.env.DEV ? consoleSink : writeDesktopLog,
  },
  loggers: [
    {
      category,
      lowestLevel: import.meta.env.DEV ? 'debug' : 'warning',
      sinks: ['frontend'],
    },
  ],
})

const log = getLogger(category)
window.addEventListener('error', () => {
  log.error('Unhandled JavaScript error', { event: 'window_error' })
})
window.addEventListener('unhandledrejection', () => {
  log.error('Unhandled promise rejection', { event: 'unhandled_rejection' })
})
