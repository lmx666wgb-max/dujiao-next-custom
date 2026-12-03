import { userApi } from '@/api/client'

export const arrivalReminderAPI = {
    /** 批量查询当前用户已订阅到货提醒的商品 */
    list: (productIds: number[]) => userApi.get('/products/arrival-reminders', {
        params: { product_ids: productIds.join(',') },
        silentBusinessError: true,
    }),
    /** 开启到货提醒 */
    enable: (productId: number) => userApi.post(`/products/${productId}/arrival-reminder`),
    /** 关闭到货提醒 */
    disable: (productId: number) => userApi.delete(`/products/${productId}/arrival-reminder`),
}
