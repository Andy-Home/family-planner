<template>
  <div class="h-full min-h-0 flex flex-col overflow-hidden">
    <!-- ================= 顶部看板 ================= -->
    <header
      class="bg-gradient-to-r from-slate-900 to-slate-800 text-white shrink-0 shadow-md relative z-20"
    >
      <div class="max-w-7xl mx-auto px-6 py-6 flex items-center justify-between">
        <div>
          <div class="text-slate-400 text-sm mb-1">家庭总资产 (不含负债)</div>
          <div class="text-4xl font-bold tracking-tight">
            ¥ {{ (totalAssets / 100).toFixed(2) }}
          </div>
        </div>
        <div class="flex gap-3">
          <button
            class="px-5 py-2.5 rounded-xl bg-white/10 hover:bg-white/20 border border-white/10 text-sm font-medium transition flex items-center gap-2"
            @click="openTxModal('income')"
          >
            📥 记收入
          </button>
          <button
            class="px-5 py-2.5 rounded-xl bg-white/10 hover:bg-white/20 border border-white/10 text-sm font-medium transition flex items-center gap-2"
            @click="openTxModal('expense')"
          >
            📤 记支出
          </button>
          <button
            class="px-5 py-2.5 rounded-xl bg-blue-500 hover:bg-blue-600 shadow-lg shadow-blue-500/30 text-sm font-medium transition flex items-center gap-2"
            @click="showTransferModal = true"
          >
            🔄 账户互转
          </button>
        </div>
      </div>
    </header>

    <!-- ================= 主体内容区 ================= -->
    <div class="flex-1 min-h-0 flex max-w-7xl w-full mx-auto px-6 py-6 gap-6 overflow-hidden">
      <!-- 左侧导航 -->
      <aside class="w-64 shrink-0 h-full flex flex-col justify-between bg-transparent">
        <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-2 pb-4 space-y-6">
          <!-- 账户列表 -->
          <div class="space-y-4">
            <div class="text-xs font-bold text-gray-400 tracking-wider">资金账户</div>
            <div v-for="group in accountGroups" :key="group.value" class="space-y-1">
              <div class="text-sm font-medium text-gray-600 flex items-center gap-2 px-2 py-1">
                <span>{{ group.icon }}</span> {{ group.label }}
              </div>
              <button
                v-for="acc in group.accounts"
                :key="acc.ID"
                :class="[
                  'w-full text-left px-3 py-2.5 rounded-xl transition flex flex-col gap-1',
                  selectedView === 'account' && selectedAccountId === acc.ID
                    ? 'bg-white shadow-sm border border-purple-100'
                    : 'hover:bg-gray-100 text-gray-700',
                ]"
                @click="selectAccount(acc.ID)"
              >
                <div class="flex justify-between items-center w-full">
                  <span class="text-sm font-medium truncate">{{ acc.Name }}</span>
                  <span class="text-sm font-bold" :class="acc.Balance < 0 ? 'text-red-500' : ''">
                    ¥{{ (acc.Balance / 100).toFixed(2) }}
                  </span>
                </div>
                <div class="text-[10px] text-gray-400 flex justify-between">
                  <span>可支配: ¥{{ (acc.UnallocatedBalance / 100).toFixed(2) }}</span>
                </div>
              </button>
            </div>
            <button
              class="w-full text-left px-3 py-2 text-sm text-purple-600 hover:text-purple-700 font-medium flex items-center gap-2"
              @click="openAccountModal()"
            >
              ➕ 新建账户
            </button>
          </div>

          <div class="border-t border-gray-200"></div>

          <!-- 导航菜单 -->
          <div class="space-y-2">
            <div class="text-xs font-bold text-gray-400 tracking-wider mb-2">数据统计</div>
            <button
              :class="[
                'w-full text-left px-3 py-2.5 rounded-xl transition flex items-center gap-3',
                selectedView === 'plans'
                  ? 'bg-white shadow-sm border border-purple-100 text-purple-600 font-bold'
                  : 'hover:bg-gray-100 text-gray-700',
              ]"
              @click="selectedView = 'plans'"
            >
              🎯 储蓄计划
            </button>
            <button
              :class="[
                'w-full text-left px-3 py-2.5 rounded-xl transition flex items-center gap-3',
                selectedView === 'all-transactions'
                  ? 'bg-white shadow-sm border border-purple-100 text-purple-600 font-bold'
                  : 'hover:bg-gray-100 text-gray-700',
              ]"
              @click="selectedView = 'all-transactions'"
            >
              📊 全部流水
            </button>
          </div>
        </div>

        <!-- 设置 -->
        <div class="shrink-0 pt-3 mt-2 border-t border-gray-200 bg-gray-50">
          <button
            class="w-full flex items-center justify-between px-3 py-2.5 text-sm font-medium text-gray-600 hover:bg-gray-100 rounded-xl transition"
            @click="showSettings = !showSettings"
          >
            <div class="flex items-center gap-2"><span>⚙️</span> 设置</div>
            <span
              class="text-xs transition-transform duration-200"
              :class="{ 'rotate-180': showSettings }"
              >▼</span
            >
          </button>
          <div v-show="showSettings" class="mt-1 space-y-1 pl-6">
            <button
              type="button"
              class="w-full text-left px-3 py-2 text-sm text-gray-500 hover:text-purple-600 hover:bg-purple-50 rounded-lg transition"
              @click="showCategoryModal = true"
            >
              📂 分类管理
            </button>
          </div>
        </div>
      </aside>

      <!-- 右侧主画布 -->
      <main
        class="flex-1 bg-white rounded-2xl shadow-sm border border-gray-100 flex flex-col overflow-hidden"
      >
        <AccountView
          v-if="selectedView === 'account'"
          ref="accountViewRef"
          :account-id="selectedAccountId"
          @open-account-modal="openAccountModal($event)"
          @open-transaction="openTxModal($event)"
          @view-detail="openTxDetail($event)"
        />

        <PlanView
          v-else-if="selectedView === 'plans'"
          ref="planViewRef"
          @open-plan-modal="openPlanModal($event)"
          @open-deposit="openDepositModal($event, false)"
          @open-withdraw="openDepositModal($event, true)"
        />

        <AllTransactionsView
          v-else-if="selectedView === 'all-transactions'"
          ref="allTxViewRef"
          @view-detail="openTxDetail($event)"
        />
      </main>
    </div>

    <!-- ================= 挂载所有弹窗 ================= -->
    <AccountModal
      v-model="showAccountModal"
      :account-data="editingAccount"
      @success="onDataChanged"
    />

    <TransactionModal
      v-model="showTransactionModal"
      :type="transactionType"
      :categories="categories"
      :default-account-id="selectedAccountId"
      :transaction-data="editingTransaction"
      @success="handleTxSuccess"
    />

    <TransferModal v-model="showTransferModal" @success="onDataChanged" />

    <PlanModal v-model="showPlanModal" :plan-data="editingPlan" @success="onDataChanged" />

    <PlanDepositModal
      v-model="showDepositModal"
      :plan-id="depositPlanId"
      :is-withdraw="depositIsWithdraw"
      @success="onDataChanged"
    />

    <!-- 抽屉与分类弹窗 -->
    <CategoryManager v-model="showCategoryModal" @success="loadCategories" />
    <TransactionDetailDrawer
      v-model="showTxDetail"
      :tx="activeTx"
      @delete="handleDeleteTx"
      @edit="handleEditTx"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useFinanceStore } from '@/stores/finance'
import AccountView from './components/AccountView.vue'
import PlanView from './components/PlanView.vue'
import AllTransactionsView from './components/AllTransactionsView.vue'
import { listCategories, deleteTransaction, type Category } from '@/api/finance'
import { toast } from '@/composables/useToast'
import AccountModal from './components/modals/AccountModal.vue'
import TransactionModal from './components/modals/TransactionModal.vue'
import TransferModal from './components/modals/TransferModal.vue'
import PlanModal from './components/modals/PlanModal.vue'
import PlanDepositModal from './components/modals/PlanDepositModal.vue'
import CategoryManager from './components/CategoryManager.vue'
import TransactionDetailDrawer from './components/TransactionDetailDrawer.vue'

const financeStore = useFinanceStore()

const selectedView = ref<'account' | 'plans' | 'all-transactions'>('account')
const selectedAccountId = ref<number>(0)
const showSettings = ref(false)
const categories = ref<Category[]>([])

const accountViewRef = ref()
const planViewRef = ref()
const allTxViewRef = ref()

// 弹窗状态
const showAccountModal = ref(false)
const editingAccount = ref<any>(null)

const showTransactionModal = ref(false)
const transactionType = ref<'income' | 'expense'>('income')
const editingTransaction = ref<any>(null) // ⭐ 新增：编辑中的交易

const showTransferModal = ref(false)

const showPlanModal = ref(false)
const editingPlan = ref<any>(null)

const showDepositModal = ref(false)
const depositPlanId = ref(0)
const depositIsWithdraw = ref(false)

const showCategoryModal = ref(false)
const showTxDetail = ref(false)
const activeTx = ref<any>(null)

const emit = defineEmits<{
  (e: 'open-account-modal', acc?: any): void
  (e: 'open-transaction', type: 'income' | 'expense'): void
  (e: 'open-transfer'): void
  (e: 'open-category-modal'): void
  (e: 'open-plan-modal', plan?: any): void
  (e: 'open-deposit', plan: any): void
  (e: 'open-withdraw', plan: any): void
  (e: 'view-detail', tx: any): void
}>()

const totalAssets = computed(() => financeStore.accounts.reduce((sum, a) => sum + a.Balance, 0))

const accountGroups = computed(() => {
  const groups = [
    { value: 'dynamic_expense', label: '动态支出', icon: '💳', accounts: [] as any[] },
    { value: 'savings', label: '储蓄账户', icon: '🏦', accounts: [] as any[] },
    { value: 'fixed_expense', label: '固定支出', icon: '🏠', accounts: [] as any[] },
  ]
  financeStore.accounts.forEach((acc) => {
    const g = groups.find((g) => g.value === acc.Group)
    if (g) g.accounts.push(acc)
  })
  return groups.filter((g) => g.accounts.length > 0)
})

const loadCategories = async () => {
  categories.value = await listCategories()
}

const selectAccount = (id: number) => {
  selectedAccountId.value = id
  selectedView.value = 'account'
}

const openAccountModal = (acc?: any) => {
  editingAccount.value = acc || null
  showAccountModal.value = true
}

// ⭐ 修改：新建交易时清空 editingTransaction
const openTxModal = (type: 'income' | 'expense') => {
  editingTransaction.value = null
  transactionType.value = type
  showTransactionModal.value = true
}

const openPlanModal = (plan?: any) => {
  editingPlan.value = plan || null
  showPlanModal.value = true
}

const openDepositModal = (plan: any, isWithdraw: boolean) => {
  depositPlanId.value = plan.ID
  depositIsWithdraw.value = isWithdraw
  showDepositModal.value = true
}

const openTxDetail = (tx: any) => {
  activeTx.value = tx
  showTxDetail.value = true
}

// ⭐ 新增：删除交易
const handleDeleteTx = async (tx: any) => {
  if (!tx?.ID) return
  if (!confirm(`确定删除「${tx.Note || '这笔交易'}」吗？删除后资金会回退。`)) return

  try {
    await deleteTransaction(tx.ID)
    toast.success('已删除')
    showTxDetail.value = false
    await onDataChanged()
  } catch (e: any) {
    toast.error(e.message || '删除失败')
  }
}

// ⭐ 新增：编辑交易
const handleEditTx = (tx: any) => {
  if (!tx?.ID) return
  editingTransaction.value = tx
  transactionType.value = tx.Type
  showTxDetail.value = false
  showTransactionModal.value = true
}

// ⭐ 新增：交易弹窗成功后的回调（区分新建/编辑）
const handleTxSuccess = async () => {
  editingTransaction.value = null
  await onDataChanged()
}

// 核心：所有弹窗成功后，统一刷新数据
const onDataChanged = async () => {
  await financeStore.loadAccounts()
  financeStore.bumpTransactions()
}

onMounted(async () => {
  await financeStore.loadAccounts()
  await loadCategories()
  if (financeStore.accounts.length > 0) selectAccount(financeStore.accounts[0].ID)
})
</script>
