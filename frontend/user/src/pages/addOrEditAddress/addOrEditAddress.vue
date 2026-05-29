<template>
  <view class="edit">
    <view class="card">
      <view class="form-row">
        <text class="label">收货人</text>
        <input v-model="form.consignee" class="input" placeholder="请填写收货人姓名" />
      </view>
      <view class="form-row">
        <text class="label">性别</text>
        <view class="radios">
          <text class="radio" :class="{ active: form.sex === '1' }" @click="form.sex = '1'">女士</text>
          <text class="radio" :class="{ active: form.sex === '0' }" @click="form.sex = '0'">先生</text>
        </view>
      </view>
      <view class="form-row">
        <text class="label">手机号</text>
        <input v-model="form.phone" class="input" type="number" maxlength="11" placeholder="请填写手机号" />
      </view>
      <view class="form-row">
        <text class="label">详细地址</text>
        <input v-model="form.detail" class="input" placeholder="街道、楼牌号等" />
      </view>
      <view class="form-row">
        <text class="label">标签</text>
        <view class="radios">
          <text
            v-for="t in ['家', '公司', '学校']"
            :key="t"
            class="radio"
            :class="{ active: form.label === t }"
            @click="form.label = t"
          >
            {{ t }}
          </text>
        </view>
      </view>
      <view class="form-row">
        <text class="label">设为默认</text>
        <switch :checked="form.isDefault === 1" @change="onDefaultChange" />
      </view>
    </view>

    <button class="save-btn" :loading="saving" @click="save">保存</button>
  </view>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { addAddress, getAddress, updateAddress } from '@/api/user'

const saving = ref(false)
const editId = ref(0)

const form = reactive({
  consignee: '',
  sex: '1',
  phone: '',
  detail: '',
  label: '家',
  isDefault: 0,
})

function onDefaultChange(e: unknown) {
  const checked = (e as { detail: { value: boolean } }).detail.value
  form.isDefault = checked ? 1 : 0
}

onLoad(async (options) => {
  if (options?.id) {
    editId.value = Number(options.id)
    uni.setNavigationBarTitle({ title: '编辑地址' })
    const res = await getAddress(editId.value)
    Object.assign(form, {
      consignee: res.data.consignee,
      sex: res.data.sex || '1',
      phone: res.data.phone,
      detail: res.data.detail,
      label: res.data.label || '家',
      isDefault: res.data.isDefault,
    })
  }
})

async function save() {
  if (!form.consignee.trim()) return uni.showToast({ title: '请填写收货人', icon: 'none' })
  if (!/^1[3-9]\d{9}$/.test(form.phone)) return uni.showToast({ title: '手机号格式不正确', icon: 'none' })
  if (!form.detail.trim()) return uni.showToast({ title: '请填写详细地址', icon: 'none' })

  saving.value = true
  try {
    if (editId.value) {
      await updateAddress({ id: editId.value, ...form })
    } else {
      await addAddress({ ...form })
    }
    uni.showToast({ title: '保存成功', icon: 'success' })
    setTimeout(() => uni.navigateBack(), 500)
  } finally {
    saving.value = false
  }
}
</script>

<style lang="scss" scoped>
.edit {
  padding: 20rpx;
}
.card {
  background: #fff;
  border-radius: 16rpx;
  padding: 0 24rpx;
}
.form-row {
  display: flex;
  align-items: center;
  padding: 28rpx 0;
  border-bottom: 1rpx solid $border;
  &:last-child {
    border-bottom: none;
  }
  .label {
    width: 160rpx;
    color: $text-main;
  }
  .input {
    flex: 1;
  }
}
.radios {
  display: flex;
  .radio {
    padding: 8rpx 28rpx;
    border-radius: 28rpx;
    background: #f4f4f4;
    margin-right: 16rpx;
    font-size: 26rpx;
    &.active {
      background: $primary;
      color: $text-main;
    }
  }
}
.save-btn {
  margin-top: 40rpx;
  background: $primary;
  color: $text-main;
  border-radius: 44rpx;
  height: 88rpx;
  line-height: 88rpx;
}
</style>
