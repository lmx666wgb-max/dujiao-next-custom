<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { adminAPI } from '@/api/admin'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { notifyError, notifySuccess } from '@/utils/notify'

const loading = ref(false)
const submitting = ref(false)
const form = reactive({
  enabled: false,
  config_version: 1,
  max_orders: 3,
})

const load = async () => {
  loading.value = true
  try {
    const response = await adminAPI.getGuestOrderQuerySettings()
    const data = (response.data?.data || {}) as Record<string, unknown>
    form.enabled = data.enabled === true
    form.config_version = Number(data.config_version || 1)
    form.max_orders = Number(data.max_orders || 3)
  } catch (err: any) {
    notifyError(err?.message || '加载游客查询设置失败')
  } finally {
    loading.value = false
  }
}

const save = async () => {
  submitting.value = true
  try {
    const response = await adminAPI.updateGuestOrderQuerySettings({
      enabled: form.enabled,
      expected_version: form.config_version,
    })
    const data = (response.data?.data || {}) as Record<string, unknown>
    form.config_version = Number(data.config_version || form.config_version)
    notifySuccess('游客查询设置已保存')
  } catch (err: any) {
    notifyError(err?.message || '保存游客查询设置失败')
  } finally {
    submitting.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="space-y-6">
    <div class="rounded-lg border p-5">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h3 class="text-base font-semibold">游客订单查询</h3>
          <p class="mt-1 text-sm text-muted-foreground">
            关闭后仅关闭查询入口与查询 API，不影响游客下单和支付。查询结果固定只返回最近 {{ form.max_orders }} 笔。
          </p>
        </div>
        <div class="flex items-center gap-3">
          <span class="text-sm text-muted-foreground">{{ form.enabled ? '已开启' : '已关闭' }}</span>
          <Switch v-model="form.enabled" :disabled="loading || submitting" />
        </div>
      </div>
      <div class="mt-4">
        <Button :disabled="loading || submitting" @click="save">保存设置</Button>
      </div>
    </div>

    <div class="rounded-lg border border-dashed p-5 text-sm text-muted-foreground">
      <p class="font-medium text-foreground">规则说明</p>
      <ul class="mt-2 list-disc space-y-1 pl-5">
        <li>游客查询只返回该邮箱+订单密码下最近 {{ form.max_orders }} 笔父订单，详情和下载也不能越过这 3 笔。</li>
        <li>游客仍需输入下单时的邮箱和订单密码，站点不再提供额外的查询入口密码。</li>
        <li>登录账号中心查看本人订单不受此开关和 3 笔限制；同邮箱游客订单会自动并入。</li>
      </ul>
    </div>
  </div>
</template>
