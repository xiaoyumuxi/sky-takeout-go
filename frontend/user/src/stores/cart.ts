import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { addCart, cleanCart, listCart, subCart, type CartItem } from '@/api/cart'

// 购物车状态，集中管理列表与增删，供点餐页和底部购物车栏共享。
export const useCartStore = defineStore('cart', () => {
  const items = ref<CartItem[]>([])

  const totalCount = computed(() => items.value.reduce((s, it) => s + it.number, 0))
  const totalAmount = computed(() =>
    items.value.reduce((s, it) => s + it.amount * it.number, 0),
  )

  // 某菜品在购物车中的数量（不区分口味，用于列表上的角标）。
  function dishCount(dishId: number) {
    return items.value
      .filter((it) => it.dishId === dishId)
      .reduce((s, it) => s + it.number, 0)
  }
  function setmealCount(setmealId: number) {
    const it = items.value.find((i) => i.setmealId === setmealId)
    return it ? it.number : 0
  }

  async function load() {
    const res = await listCart()
    items.value = res.data
  }

  async function add(data: { dishId?: number; setmealId?: number; dishFlavor?: string }) {
    await addCart(data)
    await load()
  }

  async function sub(data: { dishId?: number; setmealId?: number; dishFlavor?: string }) {
    await subCart(data)
    await load()
  }

  async function clean() {
    await cleanCart()
    items.value = []
  }

  return { items, totalCount, totalAmount, dishCount, setmealCount, load, add, sub, clean }
})
