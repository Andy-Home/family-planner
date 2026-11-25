<template>
  <div class="max-w-6xl mx-auto space-y-6 pb-12">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">💰 家庭账本</span>
    </div>

    <!-- 顶部操作区 (加点 Tab 切换) -->
    <div class="flex gap-4 border-b border-gray-200 pb-2">
      <button
        :class="[
          'text-lg font-bold pb-2 border-b-2 transition',
          activeTab === 'accounts'
            ? 'border-purple-600 text-purple-600'
            : 'border-transparent text-gray-500',
        ]"
        @click="activeTab = 'accounts'"
      >
        资金账户
      </button>
      <button
        :class="[
          'text-lg font-bold pb-2 border-b-2 transition',
          activeTab === 'plans'
            ? 'border-purple-600 text-purple-600'
            : 'border-transparent text-gray-500',
        ]"
        @click="activeTab = 'plans'"
      >
        储蓄计划
      </button>
      <button
        :class="[
          'text-lg font-bold pb-2 border-b-2 transition',
          activeTab === 'transactions'
            ? 'border-purple-600 text-purple-600'
            : 'border-transparent text-gray-500',
        ]"
        @click="activeTab = 'transactions'"
      >
        收支流水
      </button>
    </div>

    <!-- ========== 视图 1：资金账户 ========== -->
    <div v-if="activeTab === 'accounts'" class="space-y-6">
      <!-- 之前的按钮组和卡片列表保留，修改卡片里的金额展示 -->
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
          <div class="text-sm">
            <span class="text-gray-500">自由支配：</span>
            <span class="font-bold text-green-600"
              >¥{{ formatMoney(acc.UnallocatedBalance || 0) }}</span
            >
          </div>
        </div>
      </div>
    </div>

    <!-- ========== 视图 2：储蓄计划 ========== -->
    <div v-if="activeTab === 'plans'" class="space-y-6">
      <div class="flex justify-end">
        <button
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium"
          @click="showPlanModal = true"
        >
          ➕ 新建计划
        </button>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-4">
        <div
          v-for="plan in plans"
          :key="plan.ID"
          class="bg-white rounded-2xl shadow-sm border border-gray-100 p-5 space-y-4"
        >
          <div class="flex justify-between">
            <span class="font-bold">{{ plan.Name }}</span>
            <span class="text-xs text-gray-500">优先级 {{ plan.Priority }}</span>
          </div>
          <div class="text-sm text-gray-500">目标：¥{{ formatMoney(plan.TargetAmount) }}</div>
          <button
            class="w-full py-1.5 bg-green-50 text-green-600 rounded text-sm hover:bg-green-100"
            @click="openDepositModal(plan)"
          >
            💰 存入资金
          </button>
        </div>
      </div>
    </div>

    <!-- ========== 视图 3：收支流水 ========== -->
    <div
      v-if="activeTab === 'transactions'"
      class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6"
    >
      <div class="flex justify-between items-center mb-4">
        <h2 class="text-lg font-bold text-gray-800">📝 全部流水</h2>
      </div>

      <div v-if="transactions.length === 0" class="text-center text-gray-400 py-8">
        暂无流水记录
      </div>
      <div v-else class="space-y-3">
        <div
          v-for="tx in transactions"
          :key="tx.ID"
          class="flex items-center justify-between p-4 bg-gray-50 rounded-xl hover:bg-gray-100 transition"
        >
          <div class="flex items-center gap-4">
            <div
              :class="[
                'w-10 h-10 rounded-full flex items-center justify-center text-lg',
                tx.Type === 'income' ? 'bg-green-100 text-green-600' : 'bg-red-100 text-red-600',
              ]"
            >
              {{ tx.Type === 'income' ? '📥' : '📤' }}
            </div>
            <div>
              <div class="font-medium text-gray-800">{{ getAccountName(tx.AccountID) }}</div>
              <div class="text-xs text-gray-500">
                {{ formatDate(tx.Date) }} · {{ tx.Note || '无备注' }}
              </div>
            </div>
          </div>
          <div :class="['font-bold', tx.Type === 'income' ? 'text-green-600' : 'text-gray-900']">
            {{ tx.Type === 'income' ? '+' : '-' }} ¥{{ formatMoney(tx.Amount) }}
          </div>
        </div>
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
        <!-- 分类输入-->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">分类</label>
          <select
            v-model.number="transactionForm.CategoryID"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option v-for="c in getAvailableCategories()" :key="c.ID" :value="c.ID">
              {{ c.Name }}
            </option>
          </select>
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

    <!-- ========== 弹窗：新建计划 ========== -->
    <Modal v-model="showPlanModal" title="新建储蓄计划" @confirm="handleCreatePlan">
      <div class="space-y-4">
        <div>
          <label class="block text-sm font-medium">计划名称</label>
          <input
            v-model="planForm.Name"
            type="text"
            class="w-full rounded-xl border p-2"
            placeholder="如：出国旅游基金"
          />
        </div>
        <div>
          <label class="block text-sm font-medium">目标金额 (元，选填)</label>
          <input
            v-model.number="planForm.TargetAmount"
            type="number"
            class="w-full rounded-xl border p-2"
          />
        </div>
      </div>
    </Modal>

    <!-- ========== 弹窗：存入计划 ========== -->
    <Modal v-model="showDepositModal" title="存入计划" @confirm="handleDeposit">
      <div class="space-y-4">
        <p class="text-sm text-gray-600">资金将从账户的“自由支配余额”转移到该计划。</p>
        <div>
          <label class="block text-sm font-medium">选择来源账户</label>
          <select v-model.number="depositForm.AccountID" class="w-full rounded-xl border p-2">
            <option v-for="acc in financeStore.accounts" :key="acc.ID" :value="acc.ID">
              {{ acc.Name }} (可分配: ¥{{ formatMoney(acc.UnallocatedBalance) }})
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium">存入金额 (元)</label>
          <input
            v-model.number="depositForm.Amount"
            type="number"
            class="w-full rounded-xl border p-2"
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
  listPlans,
  createPlan,
  depositToPlan,
  type Plan,
  listTransactions,
  type Transaction,
  listCategories,
  type Category,
} from '@/api/finance'
import Modal from '@/components/ui/Modal.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { toast } from '@/composables/useToast'

const financeStore = useFinanceStore()
const activeTab = ref<'accounts' | 'plans' | 'transactions'>('accounts')

// --- 计划相关 ---
const plans = ref<Plan[]>([])
const showPlanModal = ref(false)
const planForm = ref({ Name: '', TargetAmount: 0, Priority: 0 })

const showDepositModal = ref(false)
const depositForm = ref({ PlanID: 0, AccountID: 0, Amount: 0 })

const transactions = ref<Transaction[]>([])
const categories = ref<Category[]>([])
// 辅助展示
const getAccountName = (id: number) =>
  financeStore.accounts.find((a) => a.ID === id)?.Name || '未知账户'
const formatDate = (iso: string) => new Date(iso).toLocaleDateString('zh-CN')
// 按收支类型过滤下拉选项
const getAvailableCategories = () => {
  return categories.value.filter((c) => c.Type === transactionForm.value.Type)
}

const loadCategories = async () => {
  categories.value = await listCategories()
}

const loadTransactions = async () => {
  transactions.value = await listTransactions()
}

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
    await loadTransactions()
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

const loadPlans = async () => {
  plans.value = await listPlans()
}

const handleCreatePlan = async () => {
  await createPlan(planForm.value)
  toast.success('计划创建成功')
  showPlanModal.value = false
  loadPlans()
}

const openDepositModal = (plan: Plan) => {
  depositForm.value = { PlanID: plan.ID, AccountID: financeStore.accounts[0]?.ID || 0, Amount: 0 }
  showDepositModal.value = true
}

const handleDeposit = async () => {
  if (depositForm.value.Amount <= 0) return toast.warning('金额必须大于0')
  try {
    await depositToPlan(depositForm.value)
    toast.success('存入成功')
    showDepositModal.value = false
    await financeStore.loadAccounts() // 刷新未分配余额
    await loadPlans()
  } catch (e: any) {
    toast.error(e.message || '存入失败')
  }
}

onMounted(() => {
  financeStore.loadAccounts()
  loadPlans()
  loadTransactions()
  loadCategories()
})
</script>
