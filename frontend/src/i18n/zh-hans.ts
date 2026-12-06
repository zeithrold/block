import type { Locale } from './i18n'

export const zhHans = {
  window: { minimize: '最小化窗口', close: '关闭窗口' },
  common: {
    back: '返回',
    continue: '继续',
    cancel: '取消',
    retry: '重试',
    copy: '复制',
    copied: '已复制',
    working: '处理中…',
  },
  setup: {
    title: '首次设置',
    account: '账号',
    accountDescription: '添加 Minecraft 账号。',
    accountReady: '已添加账号 · {{name}}',
    accountError: '无法检查已保存的账号。',
    game: '游戏',
    gameMissing: '未在 .minecraft 中找到游戏。',
    gameReady: '已在 .minecraft 中发现游戏',
    gameError: '无法检查 .minecraft 中的游戏。',
    skip: '跳过设置',
    loading: '正在检查设置…',
    readError: '无法检查此工作区的设置。',
    skipError: '无法保存设置选择。请检查 Block 是否有权写入该文件夹，然后重试。',
  },
  home: { title: '欢迎使用 Block' },
  account: {
    title: '添加账号',
    provider: { microsoft: 'Microsoft', authlib: 'Authlib', offline: '离线' },
    microsoft: {
      title: '登录 Microsoft 账号',
      browser: '使用浏览器登录',
      device: '使用设备代码',
      preparing: '正在准备 Microsoft 登录…',
      browserInstructions: '请在浏览器中登录，然后返回 Block。',
      deviceInstructions: '打开登录页面并输入以下代码。',
      waiting: '正在等待 Microsoft 登录…',
      verifying: '正在验证 Minecraft 账号…',
      link: '登录链接',
      code: '设备代码',
      open: '打开浏览器',
      browserError: '无法打开浏览器。请复制链接后手动打开。',
      copyError: '无法自动复制。请选择文本后手动复制。',
    },
    authlib: {
      title: '登录 Authlib 账号',
      server: '服务器地址',
      discovering: '正在查找 Authlib 服务器…',
      serverTitle: '正在登录 {{name}}',
      username: '{{name}} 的用户名',
      password: '{{name}} 的密码',
      signIn: '登录',
      profiles: '选择 Minecraft 角色',
      verifying: '正在验证 Authlib 账号…',
    },
    offline: {
      title: '添加离线账号',
      name: 'Minecraft 玩家名称',
      hint: '使用 1–16 个英文字母、数字或下划线。',
      add: '添加账号',
    },
    saving: '正在保存账号…',
    cancelling: '正在取消登录…',
    success: '已添加账号',
    successAccount: '{{name}} · {{provider}}',
    finish: '返回设置',
    failure: '无法登录账号',
  },
  failures: {
    'unknown': {
      reason: 'Block 无法完成登录。',
      next: '请重新登录。',
    },
    'network': {
      reason: '无法连接到登录服务。',
      next: '请检查网络连接，然后重试。',
    },
    'tls': {
      reason: '无法验证登录服务的证书。',
      next: '请检查系统时间和网络设置，然后重试。',
    },
    'rate-limited': {
      reason: 'Microsoft 收到了过多请求。',
      next: '请稍等片刻后重试。',
    },
    'unavailable': {
      reason: '登录服务暂时不可用。',
      next: '请稍后重试。',
    },
    'microsoft-service': {
      reason: 'Microsoft 无法完成登录。',
      next: '请稍后重试。',
    },
    'microsoft-config': {
      reason: '当前版本无法使用 Microsoft 应用注册。',
      next: '请使用已配置 Microsoft 登录的 Block 版本。',
    },
    'minecraft-access': {
      reason: '无法验证此账号是否拥有 Minecraft：Java 版游玩资格。',
      next: '请使用拥有 Java 版游玩资格的 Microsoft 账号登录。',
    },
    'xbox-suspended': {
      reason: '此 Xbox 账号已被暂停使用。',
      next: '请在 Xbox 上查看该账号的处罚状态。',
    },
    'xbox-family': {
      reason: 'Xbox 家庭设置限制了此账号登录。',
      next: '请让家庭组织者检查此账号的 Xbox 设置。',
    },
    'xbox-family-group': {
      reason: '此儿童账号需要加入 Xbox 家庭组。',
      next: '请让家庭组织者添加此账号，然后重试。',
    },
    'xbox-account': {
      reason: 'Xbox 无法授权此账号。',
      next: '请在 xbox.com 登录并按提示操作。',
    },
    'browser-callback': {
      reason: 'Block 无法启动本地浏览器回调。',
      next: '请改用设备代码登录。',
    },
    'authorization-declined': {
      reason: 'Microsoft 登录请求被拒绝。',
      next: '请重新登录，并在浏览器中批准请求。',
    },
    'authorization-expired': {
      reason: '授权已过期或无效。',
      next: '请重新登录以获取新链接或设备代码。',
    },
    'credential-store': {
      reason: 'Block 无法访问系统凭据存储。',
      next: '请解锁或启动系统凭据存储，然后重试。',
    },
    'account-storage': {
      reason: 'Block 无法读取或保存账号。',
      next: '请检查账号目录和系统凭据存储的访问权限，然后重试。',
    },
    'authlib-server': {
      reason: '无法在该地址找到 Authlib API。',
      next: '请检查服务器的 Authlib 地址，然后重试。',
    },
    'authlib-no-profiles': {
      reason: '此 Authlib 账号没有 Minecraft 角色。',
      next: '请先在该服务器上创建 Minecraft 角色，然后重试。',
    },
    'authlib-credentials': {
      reason: 'Authlib 服务器拒绝了登录凭据。',
      next: '请检查此服务器的用户名和密码，然后重试。',
    },
    'authlib-signin': {
      reason: 'Authlib 服务器无法完成登录。',
      next: '请检查服务器状态，然后重试。',
    },
    'offline-name': {
      reason: '玩家名称无效。',
      next: '请使用 1–16 个英文字母、数字或下划线。',
    },
  },
} satisfies Locale
