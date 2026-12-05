<script setup lang="ts">
import type { SwitchRootEmits, SwitchRootProps } from "reka-ui"
import type { HTMLAttributes } from "vue"
import { reactiveOmit } from "@vueuse/core"
import { Loader2 } from "lucide-vue-next"
import {
  SwitchRoot,
  SwitchThumb,
  useForwardPropsEmits,
} from "reka-ui"
import { cn } from "@/lib/utils"

type SwitchSize = "sm" | "md"

const props = withDefaults(defineProps<SwitchRootProps & {
  class?: HTMLAttributes["class"]
  size?: SwitchSize
  loading?: boolean
}>(), {
  size: "md",
  loading: false,
})

const emits = defineEmits<SwitchRootEmits>()

const delegatedProps = reactiveOmit(props, "class", "size", "loading")

const forwarded = useForwardPropsEmits(delegatedProps, emits)
</script>

<template>
  <SwitchRoot
    v-slot="slotProps"
    data-slot="switch"
    :data-size="size"
    :data-loading="loading ? 'true' : undefined"
    :aria-busy="loading || undefined"
    v-bind="forwarded"
    :disabled="disabled || loading"
    :class="cn('ui-switch', props.class)"
  >
    <SwitchThumb data-slot="switch-thumb" class="ui-switch-thumb">
      <Loader2 v-if="loading" class="ui-switch-spinner" aria-hidden="true" />
      <slot v-else name="thumb" v-bind="slotProps" />
    </SwitchThumb>
  </SwitchRoot>
</template>
