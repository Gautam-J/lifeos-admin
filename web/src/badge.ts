// The Today count on the Home Screen icon. iOS shows it only after the
// notification permission is granted, and only while the app runs (no service worker).
let last = 0

export const badgeSupported = () => 'setAppBadge' in navigator && 'Notification' in window
export const canAskBadge = () => badgeSupported() && Notification.permission === 'default'

export function syncBadge(count: number) {
  last = count
  if (!badgeSupported() || Notification.permission !== 'granted') return
  // A refused badge is not worth a message.
  ;(count > 0 ? navigator.setAppBadge(count) : navigator.clearAppBadge()).catch(() => {})
}

// From a tap: iOS asks only then.
export async function askBadge() {
  const granted = (await Notification.requestPermission()) === 'granted'
  if (granted) syncBadge(last)
  return granted
}
