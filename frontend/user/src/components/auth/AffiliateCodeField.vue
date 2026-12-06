<template>
  <div v-if="code">
    <label class="mb-2 flex items-center gap-1.5 text-[13px] font-semibold text-muted-foreground">
      <Ticket class="h-3.5 w-3.5 opacity-60" />
      {{ t('auth.register.affiliateCodeLabel') }}
    </label>
    <div class="relative">
      <Input
        :model-value="code"
        type="text"
        readonly
        tabindex="-1"
        aria-readonly="true"
        class="h-11 cursor-not-allowed border-border/70 bg-secondary/70 pr-10 text-muted-foreground shadow-none focus-visible:ring-0"
      />
      <Lock class="absolute right-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground/70" aria-hidden="true" />
    </div>
    <p class="mt-1.5 text-xs text-muted-foreground">{{ t('auth.register.affiliateCodeHint') }}</p>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Lock, Ticket } from 'lucide-vue-next'
import { Input } from '@/components/ui/input'

defineProps<{
  code: string
}>()

const { t } = useI18n()
</script>
