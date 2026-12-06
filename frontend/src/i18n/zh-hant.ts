import type { Locale } from './i18n'

export const zhHant = {
  window: { minimize: '最小化視窗', close: '關閉視窗' },
  common: {
    back: '返回',
    continue: '繼續',
    cancel: '取消',
    retry: '重試',
    copy: '複製',
    copied: '已複製',
    working: '處理中…',
  },
  setup: {
    title: '初次設定',
    account: '帳號',
    accountDescription: '新增 Minecraft 帳號。',
    accountReady: '已新增帳號 · {{name}}',
    accountError: '無法檢查已儲存的帳號。',
    game: '遊戲',
    gameMissing: '未在 .minecraft 中找到遊戲。',
    gameReady: '已在 .minecraft 中找到遊戲',
    gameError: '無法檢查 .minecraft 中的遊戲。',
    skip: '跳過設定',
    loading: '正在檢查設定…',
    readError: '無法檢查此工作區的設定。',
    skipError: '無法儲存設定選擇。請確認 Block 有權寫入此資料夾，然後重試。',
  },
  home: { title: '歡迎使用 Block' },
  account: {
    title: '新增帳號',
    provider: { microsoft: 'Microsoft', authlib: 'Authlib', offline: '離線' },
    microsoft: {
      title: '登入 Microsoft 帳號',
      browser: '使用瀏覽器登入',
      device: '使用裝置代碼',
      preparing: '正在準備 Microsoft 登入…',
      browserInstructions: '請在瀏覽器中登入，然後返回 Block。',
      deviceInstructions: '開啟登入頁面並輸入下列代碼。',
      waiting: '正在等待 Microsoft 登入…',
      verifying: '正在驗證 Minecraft 帳號…',
      link: '登入連結',
      code: '裝置代碼',
      open: '開啟瀏覽器',
      browserError: '無法開啟瀏覽器。請複製連結後手動開啟。',
      copyError: '無法自動複製。請選取文字後手動複製。',
    },
    authlib: {
      title: '登入 Authlib 帳號',
      server: '伺服器網址',
      discovering: '正在尋找 Authlib 伺服器…',
      serverTitle: '正在登入 {{name}}',
      username: '{{name}} 的使用者名稱',
      password: '{{name}} 的密碼',
      signIn: '登入',
      profiles: '選擇 Minecraft 角色',
      verifying: '正在驗證 Authlib 帳號…',
    },
    offline: {
      title: '新增離線帳號',
      name: 'Minecraft 玩家名稱',
      hint: '使用 1–16 個英文字母、數字或底線。',
      add: '新增帳號',
    },
    saving: '正在儲存帳號…',
    cancelling: '正在取消登入…',
    success: '已新增帳號',
    successAccount: '{{name}} · {{provider}}',
    finish: '返回設定',
    failure: '無法登入帳號',
  },
  failures: {
    'unknown': {
      reason: 'Block 無法完成登入。',
      next: '請重新登入。',
    },
    'network': {
      reason: '無法連線到登入服務。',
      next: '請檢查網路連線，然後重試。',
    },
    'tls': {
      reason: '無法驗證登入服務的憑證。',
      next: '請檢查系統時間和網路設定，然後重試。',
    },
    'rate-limited': {
      reason: 'Microsoft 收到過多要求。',
      next: '請稍等片刻後重試。',
    },
    'unavailable': {
      reason: '登入服務暫時無法使用。',
      next: '請稍後重試。',
    },
    'microsoft-service': {
      reason: 'Microsoft 無法完成登入。',
      next: '請稍後重試。',
    },
    'microsoft-config': {
      reason: '目前版本無法使用 Microsoft 應用程式註冊。',
      next: '請使用已設定 Microsoft 登入的 Block 版本。',
    },
    'minecraft-access': {
      reason: '無法確認此帳號擁有 Minecraft：Java 版遊玩資格。',
      next: '請使用擁有 Java 版遊玩資格的 Microsoft 帳號登入。',
    },
    'xbox-suspended': {
      reason: '此 Xbox 帳號已遭停權。',
      next: '請在 Xbox 查看此帳號的處分狀態。',
    },
    'xbox-family': {
      reason: 'Xbox 家庭設定限制此帳號登入。',
      next: '請家長或家庭召集人檢查此帳號的 Xbox 設定。',
    },
    'xbox-family-group': {
      reason: '此兒童帳號必須加入 Xbox 家庭群組。',
      next: '請家庭召集人加入此帳號，然後重試。',
    },
    'xbox-account': {
      reason: 'Xbox 無法授權此帳號。',
      next: '請在 xbox.com 登入並依照指示操作。',
    },
    'browser-callback': {
      reason: 'Block 無法啟動本機瀏覽器回呼。',
      next: '請改用裝置代碼登入。',
    },
    'authorization-declined': {
      reason: 'Microsoft 登入要求遭拒絕。',
      next: '請重新登入，並在瀏覽器中核准要求。',
    },
    'authorization-expired': {
      reason: '授權已過期或無效。',
      next: '請重新登入以取得新連結或裝置代碼。',
    },
    'credential-store': {
      reason: 'Block 無法存取系統認證儲存區。',
      next: '請解鎖或啟動系統認證儲存區，然後重試。',
    },
    'account-storage': {
      reason: 'Block 無法讀取或儲存帳號。',
      next: '請檢查帳號資料夾和系統認證儲存區的存取權限，然後重試。',
    },
    'authlib-server': {
      reason: '無法在此網址找到 Authlib API。',
      next: '請檢查伺服器的 Authlib 網址，然後重試。',
    },
    'authlib-no-profiles': {
      reason: '此 Authlib 帳號沒有 Minecraft 角色。',
      next: '請先在伺服器上建立 Minecraft 角色，然後重試。',
    },
    'authlib-credentials': {
      reason: 'Authlib 伺服器拒絕了登入憑證。',
      next: '請檢查此伺服器的使用者名稱和密碼，然後重試。',
    },
    'authlib-signin': {
      reason: 'Authlib 伺服器無法完成登入。',
      next: '請檢查伺服器狀態，然後重試。',
    },
    'offline-name': {
      reason: '玩家名稱無效。',
      next: '請使用 1–16 個英文字母、數字或底線。',
    },
  },
} satisfies Locale
