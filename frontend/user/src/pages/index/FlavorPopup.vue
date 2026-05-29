<template>
  <view v-if="modelValue" class="mask" @click="close">
    <view class="popup" @click.stop>
      <view class="head">
        <text class="name">{{ dish?.name }}</text>
        <text class="close" @click="close">×</text>
      </view>
      <scroll-view scroll-y class="flavors">
        <view v-for="(f, i) in parsedFlavors" :key="i" class="flavor-group">
          <text class="group-name">{{ f.name }}</text>
          <view class="tags">
            <text
              v-for="(opt, oi) in f.options"
              :key="oi"
              class="tag"
              :class="{ active: selected[i] === opt }"
              @click="selected[i] = opt"
            >
              {{ opt }}
            </text>
          </view>
        </view>
      </scroll-view>
      <view class="footer">
        <text class="price">￥{{ dish?.price.toFixed(2) }}</text>
        <button class="confirm" @click="confirm">加入购物车</button>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Dish } from '@/api/goods'

const props = defineProps<{ modelValue: boolean; dish: Dish | null }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean]; confirm: [flavor: string] }>()

interface ParsedFlavor {
  name: string
  options: string[]
}

const selected = ref<Record<number, string>>({})

const parsedFlavors = computed<ParsedFlavor[]>(() => {
  if (!props.dish?.flavors) return []
  return props.dish.flavors.map((f) => ({ name: f.name, options: parseList(f.list) }))
})

function parseList(list: string): string[] {
  if (!list) return []
  try {
    const arr = JSON.parse(list)
    if (Array.isArray(arr)) return arr.map(String)
  } catch {
    // 非 JSON，按逗号切分
  }
  return list.split(',').map((s) => s.trim()).filter(Boolean)
}

// 弹层打开时默认选中每个口味的第一项。
watch(
  () => props.modelValue,
  (v) => {
    if (v) {
      const init: Record<number, string> = {}
      parsedFlavors.value.forEach((f, i) => {
        if (f.options.length) init[i] = f.options[0]
      })
      selected.value = init
    }
  },
)

function close() {
  emit('update:modelValue', false)
}

function confirm() {
  // 组合口味描述，如 "辣度:微辣,甜度:正常"。
  const parts = parsedFlavors.value
    .map((f, i) => (selected.value[i] ? `${f.name}:${selected.value[i]}` : ''))
    .filter(Boolean)
  emit('confirm', parts.join(','))
  close()
}
</script>

<style lang="scss" scoped>
.mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 20;
  display: flex;
  align-items: flex-end;
}
.popup {
  width: 100%;
  background: #fff;
  border-radius: 24rpx 24rpx 0 0;
  padding: 24rpx;
}
.head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  .name {
    font-size: 32rpx;
    font-weight: 600;
  }
  .close {
    font-size: 48rpx;
    color: $text-sub;
    line-height: 1;
  }
}
.flavors {
  max-height: 40vh;
  margin: 20rpx 0;
}
.flavor-group {
  margin-bottom: 24rpx;
  .group-name {
    font-size: 26rpx;
    color: $text-sub;
  }
  .tags {
    display: flex;
    flex-wrap: wrap;
    margin-top: 12rpx;
  }
  .tag {
    padding: 10rpx 28rpx;
    background: #f4f4f4;
    border-radius: 28rpx;
    margin: 0 16rpx 16rpx 0;
    font-size: 26rpx;
    &.active {
      background: $primary;
      color: $text-main;
    }
  }
}
.footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-top: 1rpx solid $border;
  padding-top: 20rpx;
  .price {
    color: $red;
    font-size: 36rpx;
    font-weight: 700;
  }
  .confirm {
    background: $primary;
    color: $text-main;
    border-radius: 40rpx;
    padding: 0 48rpx;
    height: 72rpx;
    line-height: 72rpx;
  }
}
</style>
