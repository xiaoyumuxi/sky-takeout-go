<template>
  <div class="app-container">
    <HeadLable>
      <span class="page-title">{{ isEdit ? '修改员工' : '添加员工' }}</span>
    </HeadLable>

    <el-form ref="formRef" :model="form" :rules="rules" label-width="120px" style="max-width: 600px">
      <el-form-item label="账号" prop="username">
        <el-input v-model="form.username" placeholder="请输入账号" />
      </el-form-item>
      <el-form-item label="员工姓名" prop="name">
        <el-input v-model="form.name" placeholder="请输入员工姓名" />
      </el-form-item>
      <el-form-item label="手机号" prop="phone">
        <el-input v-model="form.phone" placeholder="请输入手机号" />
      </el-form-item>
      <el-form-item label="性别" prop="sex">
        <el-radio-group v-model="form.sex">
          <el-radio value="男">男</el-radio>
          <el-radio value="女">女</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item label="身份证号" prop="idNumber">
        <el-input v-model="form.idNumber" placeholder="请输入身份证号" />
      </el-form-item>
      <el-form-item>
        <el-button @click="back">取消</el-button>
        <el-button type="primary" @click="submit">保存</el-button>
        <el-button v-if="!isEdit" type="primary" plain @click="submitContinue">
          保存并继续添加
        </el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { addEmployee, getEmployee, updateEmployee } from '@/api/employee'
import HeadLable from '@/components/HeadLable.vue'

const route = useRoute()
const router = useRouter()
const formRef = ref<FormInstance>()

const id = computed(() => (route.query.id ? Number(route.query.id) : 0))
const isEdit = computed(() => !!id.value)

const form = reactive({
  id: 0,
  username: '',
  name: '',
  phone: '',
  sex: '男',
  idNumber: '',
})

const rules: FormRules = {
  username: [
    { required: true, message: '请输入账号', trigger: 'blur' },
    { pattern: /^[a-z0-9]{3,20}$/, message: '账号为3-20位小写字母或数字', trigger: 'blur' },
  ],
  name: [
    { required: true, message: '请输入员工姓名', trigger: 'blur' },
    { max: 12, message: '姓名最长12个字符', trigger: 'blur' },
  ],
  phone: [
    { required: true, message: '请输入手机号', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '手机号格式不正确', trigger: 'blur' },
  ],
  sex: [{ required: true, message: '请选择性别', trigger: 'change' }],
  idNumber: [
    { required: true, message: '请输入身份证号', trigger: 'blur' },
    {
      pattern: /(^\d{15}$)|(^\d{17}(\d|X|x)$)/,
      message: '身份证号格式不正确',
      trigger: 'blur',
    },
  ],
}

async function loadDetail() {
  if (!isEdit.value) return
  const res = await getEmployee(id.value)
  Object.assign(form, {
    id: res.data.id,
    username: res.data.username,
    name: res.data.name,
    phone: res.data.phone,
    sex: res.data.sex || '男',
    idNumber: res.data.idNumber,
  })
}

async function doSave() {
  await formRef.value?.validate()
  if (isEdit.value) {
    await updateEmployee(form)
  } else {
    await addEmployee(form)
  }
  ElMessage.success('保存成功')
}

async function submit() {
  await doSave()
  back()
}

async function submitContinue() {
  await doSave()
  formRef.value?.resetFields()
}

function back() {
  router.push('/employee')
}

loadDetail()
</script>

<style scoped>
.page-title {
  font-size: 16px;
  font-weight: 600;
}
</style>
