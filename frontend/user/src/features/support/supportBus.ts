import { ref } from 'vue'

/** 打开客服面板的全局信号，供底部导航等外部入口触发。 */
export const supportOpenSignal = ref(0)

export const requestOpenSupport = (): void => {
  supportOpenSignal.value += 1
}