export const resellerProductSettingsPermission = 'GET:/admin/resellers/product-settings'

type AdminResellerProductSettingLike = {
  reseller_id: number
  profile?: { user?: { email?: string; display_name?: string } }
}

export const buildResellerProductSettingStatusClass = (listed?: boolean) => {
  if (listed === false) return 'border-status-danger-border bg-status-danger-bg text-status-danger-fg'
  return 'border-status-ok-border bg-status-ok-bg text-status-ok-fg'
}

export const getAdminResellerProductSettingOwnerLabel = (row: AdminResellerProductSettingLike) => {
  const email = row.profile?.user?.email?.trim()
  if (email) return email
  const displayName = row.profile?.user?.display_name?.trim()
  if (displayName) return displayName
  return `#${row.reseller_id}`
}
