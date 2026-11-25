<template>
  <div class="max-w-6xl mx-auto space-y-6 pb-12">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">💰 家庭账本</span>
    </div>

    <!-- 顶部操作区 -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2 class="text-lg font-bold text-gray-800">我的账户</h2>
      <div class="flex gap-2">
        <button
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 transition shadow-md"
          @click="showAccountModal = true"
        >
          ➕ 新建账户
        </button>
        <button
          class="px-4 py-2 rounded-xl bg-green-500 text-white text-sm font-medium hover:bg-green-600 transition shadow-md"
          @click="openTransactionModal('income')"
        >
          📥 记收入
        </button>
        <button
          class="px-4 py-2 rounded-xl bg-red-500 text-white text-sm font-medium hover:bg-red-600 transition shadow-md"
          @click="openTransactionModal('expense')"
        >
          📤 记支出
        </button>
        <button
          class="px-4 py-2 rounded-xl bg-blue-500 text-white text-sm font-medium hover:bg-blue-600 transition shadow-md"
          @click="showTransferModal = true"
        >
          🔄 转账
        </button>
      </div>
    </div>

    <!-- 账户卡片列表 -->
    <div v-if="financeStore.loading" class="text-center text-gray-400 py-12">加载中...</div>
    <div v-else-if="financeStore.accounts.length === 0" class="text-center text-gray-400 py-12">
      还没有账户，请先新建
    </div>
    <div v-else class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-4">
      <div
        v-for="acc in financeStore.accounts"
        :key="acc.ID"
        class="bg-white rounded-2xl shadow-sm border border-gray-100 p-5 space-y-4"
      >
        <div class="flex items-center justify-between">
          <span class="font-bold text-gray-800">{{ acc.Name }}</span>
          <span class="text-xs px-2 py-0.5 rounded bg-gray-100 text-gray-600">{{
            getGroupLabel(acc.Group)
          }}</span>
        </div>
        <div>
          <div class="text-2xl font-bold text-gray-900">¥ {{ formatMoney(acc.Balance) }}</div>
          <div v-if="acc.AllowOverdraft" class="text-xs text-orange-500 mt-1">允许透支</div>
        </div>
        <div class="text-xs text-gray-400">初始余额：¥{{ formatMoney(acc.InitialBalance) }}</div>
      </div>
    </div>

    <!-- ============ 弹窗 1：新建账户 ============ -->
    <Modal v-model="showAccountModal" title="新建账户" @confirm="handleCreateAccount">
      <div class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">账户名称</label>
          <input
            v-model="accountForm.Name"
            type="text"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            placeholder="如：招行工资卡"
          />
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">用途分组</label>
            <select
              v-model="accountForm.Group"
              class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            >
              <option value="dynamic_expense">动态支出</option>
              <option value="savings">储蓄账户</option>
              <option value="fixed_expense">固定支出</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">载体类型</label>
            <select
              v-model="accountForm.CarrierType"
              class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            >
              <option value="bank_card">银行卡</option>
              <option value="alipay">支付宝</option>
              <option value="wechat">微信</option>
              <option value="cash">现金</option>
            </select>
          </div>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">初始余额 (元)</label>
          <input
            v-model.number="accountForm.InitialBalance"
            type="number"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          />
        </div>
        <div class="flex items-center gap-2">
          <input v-model="accountForm.AllowOverdraft" type="checkbox" class="rounded" />
          <span class="text-sm text-gray-700">允许透支</span>
        </div>
      </div>
    </Modal>

    <!-- ============ 弹窗 2：记收支 ============ -->
    <Modal
      v-model="showTransactionModal"
      :title="transactionForm.Type === 'income' ? '记收入' : '记支出'"
      @confirm="handleCreateTransaction"
    >
      <div class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">选择账户</label>
          <select
            v-model.number="transactionForm.AccountID"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option v-for="acc in financeStore.accounts" :key="acc.ID" :value="acc.ID">
              {{ acc.Name }} (余额 ¥{{ formatMoney(acc.Balance) }})
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">金额 (元)</label>
          <input
            v-model.number="transactionForm.Amount"
            type="number"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          />
        </div>
        <!-- 简化的分类输入，实际可做下拉 -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">分类 ID</label>
          <input
            v-model.number="transactionForm.CategoryID"
            type="number"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            placeholder="暂填数字 ID"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">日期</label>
          <DatePicker v-model="transactionForm.Date" />
        </div>
      </div>
    </Modal>

    <!-- ============ 弹窗 3：转账 ============ -->
    <Modal v-model="showTransferModal" title="账户转账" @confirm="handleCreateTransfer">
      <div class="space-y-4">
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">转出账户</label>
            <select
              v-model.number="transferForm.FromAccountID"
              class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            >
              <option v-for="acc in financeStore.accounts" :key="acc.ID" :value="acc.ID">
                {{ acc.Name }}
              </option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">转入账户</label>
            <select
              v-model.number="transferForm.ToAccountID"
              class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            >
              <option v-for="acc in financeStore.accounts" :key="acc.ID" :value="acc.ID">
                {{ acc.Name }}
              </option>
            </select>
          </div>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">金额 (元)</label>
          <input
            v-model.number="transferForm.Amount"
            type="number"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          />
        </div>
      </div>
    </Modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useFinanceStore } from '@/stores/finance'
import {
  createAccount,
  createTransaction,
  createTransfer,
  type CreateAccountPayload,
} from '@/api/finance'
import Modal from '@/components/ui/Modal.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { toast } from '@/composables/useToast'

const financeStore = useFinanceStore()

// ============ 格式化 ============
const formatMoney = (fen: number) => (fen / 100).toFixed(2)
const getGroupLabel = (g: string) => {
  if (g === 'dynamic_expense') return '动态支出'
  if (g === 'savings') return '储蓄'
  if (g === 'fixed_expense') return '固定支出'
  return g
}

// ============ 新建账户 ============
const showAccountModal = ref(false)
const accountForm = ref<CreateAccountPayload>({
  Name: '',
  HolderID: 1,
  Group: 'dynamic_expense',
  CarrierType: 'bank_card',
  InitialBalance: 0,
  AllowOverdraft: false,
})
const handleCreateAccount = async () => {
  try {
    await createAccount(accountForm.value)
    toast.success('账户创建成功')
    showAccountModal.value = false
    await financeStore.loadAccounts()
  } catch (e: any) {
    toast.error(e.message || '创建失败')
  }
}

// ============ 记收支 ============
const showTransactionModal = ref(false)
const transactionForm = ref({
  AccountID: 0,
  CategoryID: 1,
  Type: 'income' as 'income' | 'expense',
  Amount: 0,
  Date: new Date().toISOString().split('T')[0],
  Note: '',
})
const openTransactionModal = (type: 'income' | 'expense') => {
  transactionForm.value = {
    AccountID: financeStore.accounts[0]?.ID || 0,
    CategoryID: 1,
    Type: type,
    Amount: 0,
    Date: new Date().toISOString().split('T')[0],
    Note: '',
  }
  showTransactionModal.value = true
}
const handleCreateTransaction = async () => {
  if (!transactionForm.value.AccountID) return toast.warning('请选择账户')
  try {
    await createTransaction({
      ...transactionForm.value,
      Date: new Date(transactionForm.value.Date + 'T12:00:00').toISOString(),
    })
    toast.success('记录成功')
    showTransactionModal.value = false
    await financeStore.loadAccounts()
  } catch (e: any) {
    toast.error(e.message || '记录失败')
  }
}

// ============ 转账 ============
const showTransferModal = ref(false)
const transferForm = ref({
  FromAccountID: 0,
  ToAccountID: 0,
  Amount: 0,
  Date: new Date().toISOString().split('T')[0],
  Note: '',
})
const handleCreateTransfer = async () => {
  if (!transferForm.value.FromAccountID || !transferForm.value.ToAccountID)
    return toast.warning('请选择账户')
  try {
    await createTransfer({
      ...transferForm.value,
      Date: new Date(transferForm.value.Date + 'T12:00:00').toISOString(),
    })
    toast.success('转账成功')
    showTransferModal.value = false
    await financeStore.loadAccounts()
  } catch (e: any) {
    toast.error(e.message || '转账失败')
  }
}

onMounted(() => {
  financeStore.loadAccounts()
})
</script>
