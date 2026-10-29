<template>
  <div class="max-w-4xl mx-auto space-y-4">
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link
        to="/"
        class="hover:text-purple-600"
      >
        🏠 首页
      </router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">👥 用户管理</span>
    </div>

    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-xl font-bold">
          家庭成员
        </h2>
        <button
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 shadow-md"
          @click="openCreate"
        >
          ➕ 添加成员
        </button>
      </div>

      <div
        v-if="users.length === 0"
        class="text-center py-8 text-gray-400"
      >
        暂无成员
      </div>
      <div
        v-else
        class="space-y-2"
      >
        <div
          v-for="u in users"
          :key="u.ID"
          class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl hover:bg-purple-50/30 transition"
        >
          <div
            class="w-10 h-10 rounded-full bg-purple-100 text-purple-700 flex items-center justify-center font-bold"
          >
            {{ u.DisplayName.charAt(0) }}
          </div>
          <div class="flex-1">
            <div class="font-medium text-gray-800">
              {{ u.DisplayName }}
            </div>
            <div class="text-xs text-gray-400">
              {{ u.Username }} · {{ roleLabel(u.Role) }}
            </div>
          </div>
          <button
            class="px-3 py-1.5 rounded-lg text-xs font-medium text-purple-600 bg-purple-50 hover:bg-purple-100 transition"
            @click="openEdit(u)"
          >
            ✏️ 编辑
          </button>
          <button
            v-if="u.ID !== auth.user?.ID"
            class="px-3 py-1.5 rounded-lg text-xs font-medium text-red-600 bg-red-50 hover:bg-red-100 transition"
            @click="handleDelete(u)"
          >
            🗑️ 删除
          </button>
        </div>
      </div>
    </div>

    <!-- 添加/编辑弹窗 -->
    <Modal
      v-model="showModal"
      :title="editTarget ? '编辑成员' : '添加成员'"
      @confirm="handleSave"
    >
      <div class="space-y-3">
        <div v-if="!editTarget">
          <label class="block text-sm font-medium text-gray-700 mb-1">用户名</label>
          <input
            v-model="form.Username"
            type="text"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">显示名</label>
          <input
            v-model="form.DisplayName"
            type="text"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">角色</label>
          <select
            v-model="form.Role"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option value="admin">
              管理员
            </option>
            <option value="member">
              成员
            </option>
            <option value="viewer">
              访客
            </option>
            <option value="child">
              孩子
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ editTarget ? '密码（留空则不修改）' : '密码' }}
          </label>
          <input
            v-model="form.Password"
            type="password"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">权限覆盖（每行一个，前缀 - 表示移除）</label>
          <textarea
            v-model="permissionsText"
            rows="3"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            placeholder="例如：&#10;course:delete&#10;-workout:read_all"
          />
        </div>
      </div>
    </Modal>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import { useAuthStore } from '@/stores/auth'
import { listUsers, createUser, updateUser, deleteUser, type User } from '@/api/auth'
import { toast } from '@/composables/useToast'

const auth = useAuthStore()
const users = ref<User[]>([])
const showModal = ref(false)
const editTarget = ref<User | null>(null)
const permissionsText = ref('')

const form = reactive({
  Username: '',
  DisplayName: '',
  Role: 'member',
  Password: '',
})

function roleLabel(role: string) {
  const roleMap: Record<string, string> = {
    admin: '管理员',
    member: '成员',
    viewer: '访客',
    child: '孩子',
  }
  return roleMap[role] || role
}

async function load() {
  users.value = await listUsers()
}

function openCreate() {
  editTarget.value = null
  form.Username = ''
  form.DisplayName = ''
  form.Role = 'member'
  form.Password = ''
  permissionsText.value = ''
  showModal.value = true
}

function openEdit(u: User) {
  editTarget.value = u
  form.Username = u.Username
  form.DisplayName = u.DisplayName
  form.Role = u.Role
  form.Password = ''
  // 解析已有权限覆盖
  let override: string[] = []
  try {
    if (u.Permissions) override = JSON.parse(u.Permissions)
  } catch {
    /* ignore */
  }
  permissionsText.value = override.join('\n')
  showModal.value = true
}

async function handleSave() {
  const permissions = permissionsText.value
    .split('\n')
    .map((s) => s.trim())
    .filter(Boolean)

  try {
    if (editTarget.value) {
      await updateUser(editTarget.value.ID, {
        DisplayName: form.DisplayName,
        Role: form.Role,
        Permissions: permissions,
        Password: form.Password || undefined,
      })
    } else {
      await createUser({
        Username: form.Username,
        Password: form.Password,
        DisplayName: form.DisplayName,
        Role: form.Role,
        Permissions: permissions,
      })
    }
    showModal.value = false
    await load()
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  }
}

async function handleDelete(u: User) {
  if (!confirm(`确定删除成员「${u.DisplayName}」吗？`)) return
  try {
    await deleteUser(u.ID)
    await load()
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  }
}

onMounted(load)
</script>
