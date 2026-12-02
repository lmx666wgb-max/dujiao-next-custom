<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { adminAPI } from '@/api/admin'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { notifyError, notifySuccess } from '@/utils/notify'

const loading = ref(false)
const submitting = ref(false)
const clearing = ref(false)
const passwordSet = ref(false)
const form = reactive({
  enabled: false,
  password: '',
  password_set: false,
  config_version: 1,
  max_orders: 3,
})

const load = async () => {
  loading.value = true
  try {
    const response = await adminAPI.getGuestOrderQuerySettings()
    const data = (response.data?.data || {}) as Record<string, unknown>
    form.enabled = data.enabled === true
    form.password_set = data.password_set === true
    passwordSet.value = data.password_set === true
    form.config_version = Number(data.config_version || 1)
    form.max_orders = Number(data.max_orders || 3)
    form.password = ''
  } catch (err: any) {
    notifyError(err?.message || '加载游客查询设置失败')
  } finally {
    loading.value = false
  }
}

const save = async (passwordAction: 'keep' | 'set' | 'clear' = 'keep') => {
  if (passwordAction === 'set' && form.password.trim().length < 6) {
    notifyError('查询密码至少 6 位')
    return
  }
  submitting.value = true
  try {
    const payload: Record<string, unknown> = {
      enabled: form.enabled,
      password_action: passwordAction,
      expected_version: form.config_version,
    }
    if (passwordAction === 'set') {
      payload.password = form.password.trim()
    }
    const response = await adminAPI.updateGuestOrderQuerySettings(payload)
    const data = (response.data?.data || {}) as Record<string, unknown>
    form.password_set = data.password_set === true
    passwordSet.value = data.password_set === true
    form.config_version = Number(data.config_version || form.config_version)
    form.password = ''
    notifySuccess(passwordAction === 'clear' ? '查询密码已清除' : '游客查询设置已保存')
  } catch (err: any) {
    notifyError(err?.message || '保存游客查询设置失败')
  } finally {
    submitting.value = false
  }
}

const clearPassword = async () => {
  if (!window.confirm('清除后重新开启将不再要求查询密码，确认继续？')) return
  clearing.value = true
  try {
    await save('clear')
  } finally {
    clearing.value = false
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
    </div>

    <div class="rounded-lg border p-5 space-y-4">
      <div>
        <h3 class="text-base font-semibold">查询入口密码</h3>
        <p class="mt-1 text-sm text-muted-foreground">
          可选。设置后访客必须先输入查询密码，再输入邮箱和订单密码。关闭总开关不会清除密码。
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2 text-sm">
        <span class="text-muted-foreground">当前状态：</span>
        <span :class="passwordSet ? 'font-medium text-emerald-600' : 'text-muted-foreground'">
          {{ passwordSet ? '已设置密码' : '未设置密码（免密码查询）' }}
        </span>
      </div>
      <div class="grid gap-2 sm:max-w-md">
        <Label for="guest-query-password">{{ passwordSet ? '修改查询密码' : '设置查询密码' }}</Label>
        <Input
          id="guest-query-password"
          v-model="form.password"
          type="password"
          autocomplete="new-password"
          placeholder="留空表示保持当前密码"
          :disabled="loading || submitting"
        />
        <p class="text-xs text-muted-foreground">6–64 个字符，UTF-8 不超过 72 字节。密码只保存 bcrypt 摘要。</p>
      </div>
      <div class="flex flex-wrap gap-2">
        <Button :disabled="loading || submitting || !form.password.trim()" @click="save('set')">
          设置并保存
        </Button>
        <Button variant="outline" :disabled="loading || submitting" @click="save('keep')">
          保存开关
        </Button>
        <Button
          variant="destructive"
          :disabled="loading || submitting || clearing || !passwordSet"
          @click="clearPassword"
        >
          清除密码
        </Button>
      </div>
    </div>

    <div class="rounded-lg border border-dashed p-5 text-sm text-muted-foreground">
      <p class="font-medium text-foreground">规则说明</p>
      <ul class="mt-2 list-disc space-y-1 pl-5">
        <li>游客查询只返回该邮箱+订单密码下最近 {{ form.max_orders }} 笔父订单，详情和下载也不能越过这 3 笔。</li>
        <li>关闭再开启、修改或清除密码都会递增配置版本，旧的解锁会话立即失效。</li>
        <li>登录账号中心查看本人订单不受此开关和 3 笔限制；同邮箱游客订单会自动并入。</li>
      </ul>
    </div>
  </div>
</template>
