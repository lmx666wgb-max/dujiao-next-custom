import { computed } from 'vue'
import { useAppStore } from '@/stores/app'
import { normalizeFeatureFlags, type FeatureFlagKey, type FeatureFlagMap } from './featureFlags'

export * from './featureFlags'

/**
 * 前台功能开关统一读取入口。
 * 配置未加载或缺键时按默认全开；只有显式 false 才关闭；未知 key 一律 false。
 */
export function useFeatureFlags() {
  const appStore = useAppStore()
  const flags = computed<FeatureFlagMap>(() => normalizeFeatureFlags(appStore.config?.storefront_feature_flags))
  const enabled = (key: FeatureFlagKey) => flags.value[key] === true

  return {
    flags,
    enabled,
  }
}
