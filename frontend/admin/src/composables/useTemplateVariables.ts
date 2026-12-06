import { computed, ref } from 'vue'
import { adminAPI } from '@/api/admin'
import type {
  AdminCustomTemplateVariable,
  AdminSystemTemplateVariable,
  AdminTemplateVariableBundle,
  AdminTemplateVariableScope,
} from '@/api/types'

type VariableScope = Exclude<AdminTemplateVariableScope, 'both'>

export function useTemplateVariables(scope: VariableScope) {
  const systemVariables = ref<AdminSystemTemplateVariable[]>([])
  const customVariables = ref<AdminCustomTemplateVariable[]>([])
  const loading = ref(false)
  const loaded = ref(false)
  const error = ref('')

  const scopedSystemVariables = computed(() =>
    systemVariables.value.filter((item) => item.applies_to === 'both' || item.applies_to === scope),
  )

  const availableKeys = computed(() => [
    ...scopedSystemVariables.value.map((item) => item.key),
    ...customVariables.value.map((item) => item.key),
  ])

  const load = async (force = false) => {
    if (loading.value || (loaded.value && !force)) return
    loading.value = true
    error.value = ''
    try {
      const response = await adminAPI.getTemplateVariables()
      const data = (response.data.data || {}) as AdminTemplateVariableBundle
      systemVariables.value = data.system || []
      customVariables.value = data.custom || []
      loaded.value = true
    } catch (err: any) {
      error.value = err?.message || ''
    } finally {
      loading.value = false
    }
  }

  const refresh = () => load(true)

  const createVariable = async (payload: { key?: string; label: string; value: string }) => {
    const response = await adminAPI.createTemplateVariable(payload)
    const created = response.data.data as AdminCustomTemplateVariable
    customVariables.value = [...customVariables.value, created]
    return created
  }

  const updateVariable = async (originalKey: string, payload: { key?: string; label: string; value: string }) => {
    const response = await adminAPI.updateTemplateVariable(originalKey, payload)
    const updated = response.data.data as AdminCustomTemplateVariable
    customVariables.value = customVariables.value.map((item) => (item.key === originalKey ? updated : item))
    return updated
  }

  const deleteVariable = async (key: string) => {
    await adminAPI.deleteTemplateVariable(key)
    customVariables.value = customVariables.value.filter((item) => item.key !== key)
  }

  return {
    systemVariables,
    customVariables,
    scopedSystemVariables,
    availableKeys,
    loading,
    loaded,
    error,
    load,
    refresh,
    createVariable,
    updateVariable,
    deleteVariable,
  }
}

export type TemplateVariablesStore = ReturnType<typeof useTemplateVariables>
